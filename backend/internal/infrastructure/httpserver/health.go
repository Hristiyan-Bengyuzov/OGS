package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"ogs/internal/platform/httpx"
)

const (
	livenessPath  = "/healthz"
	readinessPath = "/readyz"

	readinessTimeout = 2 * time.Second
)

type Pinger interface {
	PingContext(ctx context.Context) error
}

type HealthResponse struct {
	Status string `json:"status"`
}

type Health struct {
	database Pinger
}

func NewHealth(database Pinger) *Health {
	return &Health{database: database}
}

func (h *Health) live(w http.ResponseWriter, _ *http.Request) {
	httpx.JSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

func (h *Health) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
	defer cancel()
	if err := h.database.PingContext(ctx); err != nil {
		slog.WarnContext(r.Context(), "not ready, the database does not answer", "error", err)
		httpx.JSON(w, http.StatusServiceUnavailable, httpx.ErrorResponse{Error: "database is unavailable"})
		return
	}
	httpx.JSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

func isProbe(path string) bool {
	return path == livenessPath || path == readinessPath
}
