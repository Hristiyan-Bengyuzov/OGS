package httpx

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

func LimitPerMinute(requests int) func(http.Handler) http.Handler {
	return httprate.LimitBy(requests, time.Minute, clientAddress, httprate.WithLimitHandler(tooManyRequests))
}

func clientAddress(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
}

func tooManyRequests(w http.ResponseWriter, _ *http.Request) {
	JSON(w, http.StatusTooManyRequests, ErrorResponse{Error: "too many attempts. wait a minute and try again"})
}
