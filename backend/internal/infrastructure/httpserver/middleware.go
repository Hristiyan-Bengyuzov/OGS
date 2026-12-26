package httpserver

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"ogs/internal/platform/httpx"

	"github.com/go-chi/chi/v5/middleware"
)

func clientIP(trustedProxies []string) func(http.Handler) http.Handler {
	if len(trustedProxies) == 0 {
		return middleware.ClientIPFromRemoteAddr
	}
	return middleware.ClientIPFromXFF(trustedProxies...)
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(ww, r)

		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}
		level := slog.LevelInfo
		if isProbe(r.URL.Path) {
			level = slog.LevelDebug
		}
		slog.Log(r.Context(), level, "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration", time.Since(start),
			"requestId", middleware.GetReqID(r.Context()),
		)
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			slog.ErrorContext(r.Context(), "panic",
				"method", r.Method,
				"path", r.URL.Path,
				"panic", rec,
				"requestId", middleware.GetReqID(r.Context()),
				"stack", string(debug.Stack()),
			)
			httpx.JSON(w, http.StatusInternalServerError, httpx.ErrorResponse{Error: "internal server error"})
		}()
		next.ServeHTTP(w, r)
	})
}
