package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var migrationSQL string

const (
	defaultDBPath    = "mobility.db"
	chicagoLatitude  = 41.8781
	chicagoLongitude = -87.6298
)

type App struct {
	db            *sql.DB
	weatherClient *WeatherClient
	now           func() time.Time
}

type TopArea struct {
	ID                  int
	Name                string
	AverageTrips        float64
	Rank                int
	ObservedWeekday     int
	ObservedHour        int
	UsedWeekdayFallback bool
}

type Weather struct {
	Temperature   float64 `json:"temperature"`
	Precipitation float64 `json:"precipitation"`
	WeatherCode   int     `json:"weatherCode"`
	WindSpeed     float64 `json:"windSpeed"`
}

type Recommendation struct {
	Action          string  `json:"action"`
	CommunityArea   string  `json:"communityArea"`
	CommunityAreaID int     `json:"communityAreaId"`
	Reason          string  `json:"reason"`
	Historical      TopArea `json:"historical"`
	Weather         Weather `json:"weather"`
	GeneratedAt     string  `json:"generatedAt"`
}

type WeatherClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func main() {
	dbPath := getenv("DB_PATH", defaultDBPath)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec(migrationSQL); err != nil {
		log.Fatalf("apply migration: %v", err)
	}

	app := &App{
		db: db,
		weatherClient: &WeatherClient{
			BaseURL:    getenv("WEATHER_BASE_URL", "https://api.open-meteo.com/v1/forecast"),
			HTTPClient: &http.Client{Timeout: 8 * time.Second},
		},
		now: time.Now,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", app.healthHandler)
	mux.HandleFunc("GET /api/recommendation", app.recommendationHandler)
	mux.HandleFunc("GET /api/meta", app.metaHandler)

	port := getenv("PORT", "8080")
	addr := ":" + port
	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, cors(mux)))
}

func (a *App) healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) metaHandler(w http.ResponseWriter, r *http.Request) {
	var trips int
	var minTS sql.NullString
	var maxTS sql.NullString
	if err := a.db.QueryRow("SELECT COUNT(*), MIN(trip_start_timestamp), MAX(trip_start_timestamp) FROM trips").Scan(&trips, &minTS, &maxTS); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"tripCount":         trips,
		"dataset":           "Chicago Transportation Network Providers Trips",
		"minTripStart":      minTS.String,
		"maxTripStart":      maxTS.String,
		"serverTimeChicago": a.now().In(chicagoLocation()).Format(time.RFC3339),
	})
}

func (a *App) recommendationHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	chicagoNow := a.now().In(chicagoLocation())

	weekday := int(chicagoNow.Weekday())
	hour := chicagoNow.Hour()

	top, err := topHistoricalArea(ctx, a.db, weekday, hour)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusServiceUnavailable, "not enough historical data for the current weekday/hour; run the importer first")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	weather, err := a.weatherClient.Current(ctx, chicagoLatitude, chicagoLongitude)
	if err != nil {
		writeError(w, http.StatusBadGateway, "live weather service unavailable: "+err.Error())
		return
	}

	result := BuildRecommendation(top, weather, chicagoNow)
	writeJSON(w, http.StatusOK, result)
}

func (c *WeatherClient) Current(ctx context.Context, latitude, longitude float64) (Weather, error) {
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return Weather{}, err
	}
	q := u.Query()
	q.Set("latitude", fmt.Sprintf("%f", latitude))
	q.Set("longitude", fmt.Sprintf("%f", longitude))
	q.Set("current", "temperature_2m,precipitation,weather_code,wind_speed_10m")
	q.Set("timezone", "America/Chicago")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Weather{}, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return Weather{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Weather{}, fmt.Errorf("weather API returned HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Current struct {
			Temperature   float64 `json:"temperature_2m"`
			Precipitation float64 `json:"precipitation"`
			WeatherCode   int     `json:"weather_code"`
			WindSpeed     float64 `json:"wind_speed_10m"`
		} `json:"current"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return Weather{}, fmt.Errorf("decode weather response: %w", err)
	}
	return Weather{
		Temperature:   payload.Current.Temperature,
		Precipitation: payload.Current.Precipitation,
		WeatherCode:   payload.Current.WeatherCode,
		WindSpeed:     payload.Current.WindSpeed,
	}, nil
}

func BuildRecommendation(top TopArea, weather Weather, now time.Time) Recommendation {
	adverse := weather.Precipitation >= 1.0 || weather.WindSpeed >= 35 || weather.WeatherCode >= 51
	action := "Maintain normal vehicle availability"
	timeframe := "this weekday and hour"
	if top.ObservedHour != now.In(chicagoLocation()).Hour() || top.ObservedWeekday != int(now.In(chicagoLocation()).Weekday()) {
		if top.UsedWeekdayFallback {
			timeframe = fmt.Sprintf("the nearest historically populated weekday/hour slot (weekday %d at %02d:00)", top.ObservedWeekday, top.ObservedHour)
		} else {
			timeframe = fmt.Sprintf("the nearest historically populated hour (%02d:00) on this weekday", top.ObservedHour)
		}
	}
	reason := fmt.Sprintf("%s ranks #1 for historical pickup demand at %s, averaging %.1f trips per observed day.",
		top.Name, timeframe, top.AverageTrips)

	if adverse {
		action = "Increase vehicle availability"
		reason = fmt.Sprintf("%s ranks #1 for historical pickup demand at %s, averaging %.1f trips per observed day. Current adverse weather (%.1f mm precipitation, %.1f km/h wind, weather code %d) may add mobility pressure.",
			top.Name, timeframe, top.AverageTrips, weather.Precipitation, weather.WindSpeed, weather.WeatherCode)
	}

	return Recommendation{
		Action:          action,
		CommunityArea:   top.Name,
		CommunityAreaID: top.ID,
		Reason:          reason,
		Historical:      top,
		Weather:         weather,
		GeneratedAt:     now.UTC().Format(time.RFC3339),
	}
}

// Meaningful aggregation and ranking happens in SQLite, not Go.
func topHistoricalArea(ctx context.Context, db *sql.DB, weekday, hour int) (TopArea, error) {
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

	var out TopArea
	err := db.QueryRowContext(ctx, q, weekday, weekday, hour, weekday).Scan(
		&out.ID, &out.Name, &out.AverageTrips, &out.Rank, &out.ObservedWeekday, &out.ObservedHour, &out.UsedWeekdayFallback,
	)
	return out, err
}

func chicagoLocation() *time.Location {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		return time.UTC
	}
	return loc
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Keep strconv/strings referenced in this single-file backend for future importer compatibility.
var _, _ = strconv.Atoi, strings.TrimSpace
