package service

import (
	"context"
	"fmt"
	"time"

	"github.com/example/chicago-mobility-advisor/backend/internal/model"
	"github.com/example/chicago-mobility-advisor/backend/internal/platform/timeutil"
)

const (
	ChicagoLatitude  = 41.8781
	ChicagoLongitude = -87.6298
)

type TopAreaRepository interface {
	TopHistoricalArea(ctx context.Context, weekday, hour int) (model.TopArea, error)
}

type WeatherProvider interface {
	Current(ctx context.Context, latitude, longitude float64) (model.Weather, error)
}

type RecommendationService struct {
	tripRepo        TopAreaRepository
	weatherProvider WeatherProvider
	now             func() time.Time
}

func NewRecommendationService(tripRepo TopAreaRepository, weatherProvider WeatherProvider, now func() time.Time) *RecommendationService {
	return &RecommendationService{tripRepo: tripRepo, weatherProvider: weatherProvider, now: now}
}

func (s *RecommendationService) GetRecommendation(ctx context.Context) (model.Recommendation, error) {
	chicagoNow := s.now().In(timeutil.ChicagoLocation())
	weekday := int(chicagoNow.Weekday())
	hour := chicagoNow.Hour()

	top, err := s.tripRepo.TopHistoricalArea(ctx, weekday, hour)
	if err != nil {
		return model.Recommendation{}, err
	}

	weather, err := s.weatherProvider.Current(ctx, ChicagoLatitude, ChicagoLongitude)
	if err != nil {
		return model.Recommendation{}, err
	}

	return BuildRecommendation(top, weather, chicagoNow), nil
}

func BuildRecommendation(top model.TopArea, weather model.Weather, now time.Time) model.Recommendation {
	adverse := weather.Precipitation >= 1.0 || weather.WindSpeed >= 35 || weather.WeatherCode >= 51
	action := "Maintain normal vehicle availability"
	timeframe := "this weekday and hour"
	chicagoNow := now.In(timeutil.ChicagoLocation())

	if top.ObservedHour != chicagoNow.Hour() || top.ObservedWeekday != int(chicagoNow.Weekday()) {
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

	return model.Recommendation{
		Action:          action,
		CommunityArea:   top.Name,
		CommunityAreaID: top.ID,
		Reason:          reason,
		Historical:      top,
		Weather:         weather,
		GeneratedAt:     now.UTC().Format(time.RFC3339),
	}
}
