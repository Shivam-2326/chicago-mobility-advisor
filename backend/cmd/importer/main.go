package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

const (
	datasetURL = "https://data.cityofchicago.org/resource/6dvr-xwnh.json"
)

type row struct {
	TripID              string `json:"trip_id"`
	TripStartTimestamp  string `json:"trip_start_timestamp"`
	PickupCommunityArea string `json:"pickup_community_area"`
	TripSeconds         string `json:"trip_seconds"`
	TripMiles           string `json:"trip_miles"`
}

func main() {
	limit := flag.Int("limit", 50000, "maximum rows to import")
	dbPath := flag.String("db", "mobility.db", "SQLite database path")
	flag.Parse()

	db, err := sql.Open("sqlite", *dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := ensureSchema(db); err != nil {
		log.Fatal(err)
	}
	if err := seedAreas(db); err != nil {
		log.Fatal(err)
	}

	rows, err := fetchRows(context.Background(), *limit)
	if err != nil {
		log.Fatal(err)
	}

	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO trips
		(id, trip_start_timestamp, pickup_community_area, trip_seconds, trip_miles)
		VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	inserted := 0
	for _, r := range rows {
		area, err := strconv.Atoi(r.PickupCommunityArea)
		if err != nil || area < 1 || area > 77 || r.TripID == "" {
			continue
		}
		seconds, _ := strconv.Atoi(r.TripSeconds)
		miles, _ := strconv.ParseFloat(r.TripMiles, 64)
		if _, err := stmt.Exec(r.TripID, normalizeTime(r.TripStartTimestamp), area, seconds, miles); err != nil {
			log.Fatal(err)
		}
		inserted++
	}
	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	log.Printf("import complete: %d rows attempted from %d downloaded", inserted, len(rows))
}

func fetchRows(ctx context.Context, limit int) ([]row, error) {
	u, _ := url.Parse(datasetURL)
	q := u.Query()
	q.Set("$select", "trip_id,trip_start_timestamp,pickup_community_area,trip_seconds,trip_miles")
	q.Set("$where", "pickup_community_area IS NOT NULL")
	q.Set("$limit", strconv.Itoa(limit))
	q.Set("$order", "trip_start_timestamp DESC")
	u.RawQuery = q.Encode()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Chicago trip dataset from %s: %w", datasetURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("dataset API returned %s", resp.Status)
	}
	var rows []row
	err = json.NewDecoder(resp.Body).Decode(&rows)
	return rows, err
}

func normalizeTime(s string) string {
	t, err := time.Parse("2006-01-02T15:04:05.000", s)
	if err == nil {
		return t.Format("2006-01-02 15:04:05")
	}
	return s
}

func ensureSchema(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS community_areas (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
	CREATE TABLE IF NOT EXISTS trips (
		id TEXT PRIMARY KEY, trip_start_timestamp TEXT NOT NULL,
		pickup_community_area INTEGER NOT NULL, trip_seconds INTEGER, trip_miles REAL,
		FOREIGN KEY (pickup_community_area) REFERENCES community_areas(id));
	CREATE INDEX IF NOT EXISTS idx_trips_time_area ON trips(trip_start_timestamp, pickup_community_area);`)
	return err
}

func seedAreas(db *sql.DB) error {
	areas := []string{
		"Rogers Park", "West Ridge", "Uptown", "Lincoln Square", "North Center", "Lake View", "Lincoln Park", "Near North Side",
		"Edison Park", "Norwood Park", "Jefferson Park", "Forest Glen", "North Park", "Albany Park", "Portage Park", "Irving Park",
		"Dunning", "Montclare", "Belmont Cragin", "Hermosa", "Avondale", "Logan Square", "Humboldt Park", "West Town", "Austin",
		"West Garfield Park", "East Garfield Park", "Near West Side", "North Lawndale", "South Lawndale", "Lower West Side",
		"Loop", "Near South Side", "Armour Square", "Douglas", "Oakland", "Fuller Park", "Grand Boulevard", "Kenwood", "Washington Park",
		"Hyde Park", "Woodlawn", "South Shore", "Chatham", "Avalon Park", "South Chicago", "Burnside", "Calumet Heights", "Roseland",
		"Pullman", "South Deering", "East Side", "West Pullman", "Riverdale", "Hegewisch", "Garfield Ridge", "Archer Heights",
		"Brighton Park", "McKinley Park", "Bridgeport", "New City", "West Elsdon", "Gage Park", "Clearing", "West Lawn", "Chicago Lawn",
		"West Englewood", "Englewood", "Greater Grand Crossing", "Ashburn", "Auburn Gresham", "Beverly", "Washington Heights",
		"Mount Greenwood", "Morgan Park", "O'Hare", "Edgewater",
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare("INSERT OR IGNORE INTO community_areas(id, name) VALUES (?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, name := range areas {
		if _, err := stmt.Exec(i+1, name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

var _ = os.Stdout
