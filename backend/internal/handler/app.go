package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/example/chicago-mobility-advisor/backend/internal/platform/httpx"
	"github.com/example/chicago-mobility-advisor/backend/internal/service"
)

type App struct {
	metaService           *service.MetaService
	recommendationService *service.RecommendationService
}

func NewApp(metaService *service.MetaService, recommendationService *service.RecommendationService) *App {
	return &App{metaService: metaService, recommendationService: recommendationService}
}

func (a *App) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", a.Health)
	mux.HandleFunc("GET /api/meta", a.Meta)
	mux.HandleFunc("GET /api/recommendation", a.Recommendation)
}

func (a *App) Health(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) Meta(w http.ResponseWriter, r *http.Request) {
	meta, err := a.metaService.GetMeta(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, meta)
}

func (a *App) Recommendation(w http.ResponseWriter, r *http.Request) {
	recommendation, err := a.recommendationService.GetRecommendation(r.Context())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not enough historical data for the current weekday/hour; run the importer first")
			return
		}
		httpx.WriteError(w, http.StatusBadGateway, "live weather service unavailable: "+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, recommendation)
}
