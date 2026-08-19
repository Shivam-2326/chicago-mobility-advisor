package main

import (
	"database/sql"
	_ "embed"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/example/chicago-mobility-advisor/backend/internal/handler"
	"github.com/example/chicago-mobility-advisor/backend/internal/platform/httpx"
	"github.com/example/chicago-mobility-advisor/backend/internal/repository"
	"github.com/example/chicago-mobility-advisor/backend/internal/service"
	_ "modernc.org/sqlite"
)

//go:embed migrations/001_init.sql
var migrationSQL string

const defaultDBPath = "mobility.db"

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

	tripRepo := repository.NewTripRepository(db)
	metaRepo := repository.NewMetaRepository(db)
	weatherService := service.NewWeatherService(
		getenv("WEATHER_BASE_URL", "https://api.open-meteo.com/v1/forecast"),
		&http.Client{Timeout: 8 * time.Second},
	)
	metaService := service.NewMetaService(metaRepo, time.Now)
	recommendationService := service.NewRecommendationService(tripRepo, weatherService, time.Now)
	app := handler.NewApp(metaService, recommendationService)

	mux := http.NewServeMux()
	app.Register(mux)

	port := getenv("PORT", "8080")
	addr := ":" + port
	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, httpx.CORS(mux)))
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
