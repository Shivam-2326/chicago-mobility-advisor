package service

import (
	"context"
	"time"

	"github.com/example/chicago-mobility-advisor/backend/internal/model"
	"github.com/example/chicago-mobility-advisor/backend/internal/platform/timeutil"
)

type MetaStatsRepository interface {
	Stats(ctx context.Context) (tripCount int, minTripStart, maxTripStart string, err error)
}

type MetaService struct {
	repo MetaStatsRepository
	now  func() time.Time
}

func NewMetaService(repo MetaStatsRepository, now func() time.Time) *MetaService {
	return &MetaService{repo: repo, now: now}
}

func (s *MetaService) GetMeta(ctx context.Context) (model.Meta, error) {
	tripCount, minTripStart, maxTripStart, err := s.repo.Stats(ctx)
	if err != nil {
		return model.Meta{}, err
	}

	return model.Meta{
		TripCount:         tripCount,
		Dataset:           "Chicago Transportation Network Providers Trips",
		MinTripStart:      minTripStart,
		MaxTripStart:      maxTripStart,
		ServerTimeChicago: s.now().In(timeutil.ChicagoLocation()).Format(time.RFC3339),
	}, nil
}
