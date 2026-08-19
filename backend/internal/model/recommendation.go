package model

import "time"

type TopArea struct {
	ID                  int     `json:"id"`
	Name                string  `json:"name"`
	AverageTrips        float64 `json:"averageTrips"`
	Rank                int     `json:"rank"`
	ObservedWeekday     int     `json:"observedWeekday"`
	ObservedHour        int     `json:"observedHour"`
	UsedWeekdayFallback bool    `json:"usedWeekdayFallback"`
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

type Meta struct {
	TripCount         int    `json:"tripCount"`
	Dataset           string `json:"dataset"`
	MinTripStart      string `json:"minTripStart"`
	MaxTripStart      string `json:"maxTripStart"`
	ServerTimeChicago string `json:"serverTimeChicago"`
}

var _ = time.Time{}
