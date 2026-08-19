package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/example/chicago-mobility-advisor/backend/internal/model"
)

type WeatherService struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewWeatherService(baseURL string, httpClient *http.Client) *WeatherService {
	return &WeatherService{BaseURL: baseURL, HTTPClient: httpClient}
}

func (s *WeatherService) Current(ctx context.Context, latitude, longitude float64) (model.Weather, error) {
	u, err := url.Parse(s.BaseURL)
	if err != nil {
		return model.Weather{}, err
	}
	q := u.Query()
	q.Set("latitude", fmt.Sprintf("%f", latitude))
	q.Set("longitude", fmt.Sprintf("%f", longitude))
	q.Set("current", "temperature_2m,precipitation,weather_code,wind_speed_10m")
	q.Set("timezone", "America/Chicago")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return model.Weather{}, err
	}
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return model.Weather{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return model.Weather{}, fmt.Errorf("weather API returned HTTP %d", resp.StatusCode)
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
		return model.Weather{}, fmt.Errorf("decode weather response: %w", err)
	}

	return model.Weather{
		Temperature:   payload.Current.Temperature,
		Precipitation: payload.Current.Precipitation,
		WeatherCode:   payload.Current.WeatherCode,
		WindSpeed:     payload.Current.WindSpeed,
	}, nil
}
