package repository

import (
	"context"
	"database/sql"

	"github.com/example/chicago-mobility-advisor/backend/internal/model"
)

type TripRepository struct {
	db *sql.DB
}

func NewTripRepository(db *sql.DB) *TripRepository {
	return &TripRepository{db: db}
}

func (r *TripRepository) TopHistoricalArea(ctx context.Context, weekday, hour int) (model.TopArea, error) {
	const q = `
	WITH slots AS (
		SELECT DISTINCT
			CAST(strftime('%w', trip_start_timestamp) AS INTEGER) AS observed_weekday,
			CAST(strftime('%H', trip_start_timestamp) AS INTEGER) AS observed_hour
		FROM trips
	),
	chosen_slot AS (
		SELECT
			observed_weekday,
			observed_hour,
			CASE WHEN observed_weekday = ? THEN 0 ELSE 1 END AS used_weekday_fallback
		FROM slots
		ORDER BY
			CASE WHEN observed_weekday = ? THEN 0 ELSE 1 END ASC,
			ABS(observed_hour - ?) ASC,
			ABS(observed_weekday - ?) ASC,
			observed_weekday ASC,
			observed_hour ASC
		LIMIT 1
	),
	daily_counts AS (
		SELECT
			pickup_community_area,
			DATE(trip_start_timestamp) AS trip_date,
			COUNT(*) AS trips,
			CAST(strftime('%w', trip_start_timestamp) AS INTEGER) AS observed_weekday,
			CAST(strftime('%H', trip_start_timestamp) AS INTEGER) AS observed_hour
		FROM trips
		WHERE CAST(strftime('%w', trip_start_timestamp) AS INTEGER) = (SELECT observed_weekday FROM chosen_slot)
		  AND CAST(strftime('%H', trip_start_timestamp) AS INTEGER) = (SELECT observed_hour FROM chosen_slot)
		GROUP BY pickup_community_area, DATE(trip_start_timestamp)
	),
	ranked AS (
		SELECT
			d.pickup_community_area,
			d.observed_weekday,
			d.observed_hour,
			AVG(d.trips) AS average_trips,
			RANK() OVER (ORDER BY AVG(d.trips) DESC) AS demand_rank
		FROM daily_counts d
		GROUP BY d.pickup_community_area, d.observed_weekday, d.observed_hour
	)
	SELECT r.pickup_community_area, c.name, r.average_trips, r.demand_rank, r.observed_weekday, r.observed_hour, cs.used_weekday_fallback
	FROM ranked r
	JOIN community_areas c ON c.id = r.pickup_community_area
	CROSS JOIN chosen_slot cs
	ORDER BY r.demand_rank, r.pickup_community_area
	LIMIT 1`

	var out model.TopArea
	err := r.db.QueryRowContext(ctx, q, weekday, weekday, hour, weekday).Scan(
		&out.ID, &out.Name, &out.AverageTrips, &out.Rank, &out.ObservedWeekday, &out.ObservedHour, &out.UsedWeekdayFallback,
	)
	return out, err
}
