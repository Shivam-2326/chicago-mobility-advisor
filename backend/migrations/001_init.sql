CREATE TABLE IF NOT EXISTS community_areas (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS trips (
    id TEXT PRIMARY KEY,
    trip_start_timestamp TEXT NOT NULL,
    pickup_community_area INTEGER NOT NULL,
    trip_seconds INTEGER,
    trip_miles REAL,
    FOREIGN KEY (pickup_community_area) REFERENCES community_areas(id)
);

CREATE INDEX IF NOT EXISTS idx_trips_time_area
ON trips(trip_start_timestamp, pickup_community_area);
