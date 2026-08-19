package repository

import (
	"context"
	"database/sql"

	"github.com/example/chicago-mobility-advisor/backend/internal/model"
)

type MetaRepository struct {
	db *sql.DB
}

func NewMetaRepository(db *sql.DB) *MetaRepository {
	return &MetaRepository{db: db}
}

func (r *MetaRepository) Stats(ctx context.Context) (tripCount int, minTripStart, maxTripStart string, err error) {
	var minTS sql.NullString
	var maxTS sql.NullString
	err = r.db.QueryRowContext(ctx, "SELECT COUNT(*), MIN(trip_start_timestamp), MAX(trip_start_timestamp) FROM trips").Scan(&tripCount, &minTS, &maxTS)
	if err != nil {
		return 0, "", "", err
	}
	return tripCount, minTS.String, maxTS.String, nil
}

var _ model.Meta
