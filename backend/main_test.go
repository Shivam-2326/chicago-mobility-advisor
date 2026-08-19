package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestBuildRecommendationAdverseWeather(t *testing.T) {
	top := TopArea{ID: 8, Name: "Near North Side", AverageTrips: 100}
	w := Weather{Precipitation: 2.0, WindSpeed: 10, WeatherCode: 61}
	got := BuildRecommendation(top, w, time.Now())
	if got.Action != "Increase vehicle availability" {
		t.Fatalf("got %q", got.Action)
	}
}

func TestTopHistoricalAreaUsesSQLRanking(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
	CREATE TABLE community_areas (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
	CREATE TABLE trips (id TEXT PRIMARY KEY, trip_start_timestamp TEXT NOT NULL, pickup_community_area INTEGER NOT NULL);
	INSERT INTO community_areas VALUES (8,'Near North Side'),(32,'Loop');
	INSERT INTO trips VALUES
	('a','2025-01-06 18:00:00',8),('b','2025-01-06 18:15:00',8),('c','2025-01-06 18:30:00',8),
	('d','2025-01-13 18:00:00',8),('e','2025-01-13 18:15:00',8),
	('f','2025-01-06 18:00:00',32);`); err != nil {
		t.Fatal(err)
	}

	got, err := topHistoricalArea(context.Background(), db, 1, 18) // Monday
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 8 || got.Rank != 1 {
		t.Fatalf("unexpected top area: %+v", got)
	}
	if got.ObservedWeekday != 1 || got.ObservedHour != 18 {
		t.Fatalf("unexpected observed slot: %+v", got)
	}
}

func TestTopHistoricalAreaFallsBackToNearestHourOnSameWeekday(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
	CREATE TABLE community_areas (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
	CREATE TABLE trips (id TEXT PRIMARY KEY, trip_start_timestamp TEXT NOT NULL, pickup_community_area INTEGER NOT NULL);
	INSERT INTO community_areas VALUES (8,'Near North Side'),(32,'Loop');
	INSERT INTO trips VALUES
	('a','2025-01-06 18:00:00',8),('b','2025-01-06 18:15:00',8),('c','2025-01-06 18:30:00',8),
	('d','2025-01-06 20:00:00',32);`); err != nil {
		t.Fatal(err)
	}

	got, err := topHistoricalArea(context.Background(), db, 1, 19) // Monday 19:00 has no data, 18:00 and 20:00 do
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 8 || got.Rank != 1 {
		t.Fatalf("unexpected top area: %+v", got)
	}
	if got.ObservedWeekday != 1 || got.ObservedHour != 18 || got.UsedWeekdayFallback {
		t.Fatalf("expected same-weekday fallback to 18:00, got %+v", got)
	}
}

func TestTopHistoricalAreaFallsBackAcrossWeekdaysWhenNeeded(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
	CREATE TABLE community_areas (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
	CREATE TABLE trips (id TEXT PRIMARY KEY, trip_start_timestamp TEXT NOT NULL, pickup_community_area INTEGER NOT NULL);
	INSERT INTO community_areas VALUES (8,'Near North Side'),(32,'Loop');
	INSERT INTO trips VALUES
	('a','2025-01-06 18:00:00',8),('b','2025-01-06 18:15:00',8),
	('c','2025-01-07 20:00:00',32);`); err != nil {
		t.Fatal(err)
	}

	got, err := topHistoricalArea(context.Background(), db, 3, 19) // Wednesday has no data at all
	if err != nil {
		t.Fatal(err)
	}
	if got.ObservedHour != 18 && got.ObservedHour != 20 {
		t.Fatalf("unexpected fallback slot: %+v", got)
	}
	if !got.UsedWeekdayFallback {
		t.Fatalf("expected weekday fallback, got %+v", got)
	}
}

func TestWeatherClientFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := &WeatherClient{BaseURL: server.URL, HTTPClient: server.Client()}
	if _, err := client.Current(context.Background(), 41.8, -87.6); err == nil {
		t.Fatal("expected error")
	}
}

func TestRecommendationHandlerReturns200WhenCurrentWeekdayHasNoData(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
	CREATE TABLE community_areas (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
	CREATE TABLE trips (id TEXT PRIMARY KEY, trip_start_timestamp TEXT NOT NULL, pickup_community_area INTEGER NOT NULL);
	INSERT INTO community_areas VALUES (8,'Near North Side');
	INSERT INTO trips VALUES ('a','2025-01-06 18:00:00',8);`); err != nil {
		t.Fatal(err)
	}

	weatherServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"current": map[string]any{
				"temperature_2m": 20.0,
				"precipitation":  0.0,
				"weather_code":   1,
				"wind_speed_10m": 5.0,
			},
		})
	}))
	defer weatherServer.Close()

	app := &App{
		db:            db,
		weatherClient: &WeatherClient{BaseURL: weatherServer.URL, HTTPClient: weatherServer.Client()},
		now: func() time.Time {
			return time.Date(2025, 1, 6, 19, 0, 0, 0, chicagoLocation())
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/recommendation", nil)
	rr := httptest.NewRecorder()
	app.recommendationHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestRecommendationHandlerReturns503WhenTripsTableIsEmpty(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
	CREATE TABLE community_areas (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
	CREATE TABLE trips (id TEXT PRIMARY KEY, trip_start_timestamp TEXT NOT NULL, pickup_community_area INTEGER NOT NULL);`); err != nil {
		t.Fatal(err)
	}

	weatherServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"current": map[string]any{
				"temperature_2m": 20.0,
				"precipitation":  0.0,
				"weather_code":   1,
				"wind_speed_10m": 5.0,
			},
		})
	}))
	defer weatherServer.Close()

	app := &App{
		db:            db,
		weatherClient: &WeatherClient{BaseURL: weatherServer.URL, HTTPClient: weatherServer.Client()},
		now: func() time.Time {
			return time.Date(2025, 1, 8, 19, 0, 0, 0, chicagoLocation())
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/recommendation", nil)
	rr := httptest.NewRecorder()
	app.recommendationHandler(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d body=%s", rr.Code, rr.Body.String())
	}
}
