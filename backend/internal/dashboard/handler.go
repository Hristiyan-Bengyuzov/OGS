package dashboard

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/user"

	"github.com/go-chi/chi/v5"
)

const (
	keepAliveInterval = 25 * time.Second
	retryMillis       = 3000
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Use(auth.RequireRole(string(user.RoleAdministrator)))
	r.Get("/", h.events)
	return r
}

// @Summary      Stream dashboard events
// @Description  Administrators only. A Server-Sent Events stream (text/event-stream) that stays open. Send the token in the Authorization header, so read it with fetch or an SSE client that supports headers, not with the browser's EventSource. The first event is stats; after that every change sends its own event followed by a new stats event. Events: review.queued (a review was flagged or hidden by Jev or by policy, when it is written or its text is edited; data is a ModerationReviewResponse), review.moderated (an administrator approved or hid a review; ModerationReviewResponse), refund.requested (a new refund request with its automatic decision, approved or pending; RefundResponse), refund.decided (an administrator approved or rejected a refund request; RefundResponse), refund.failed (the bank returned the money of an approved refund; RefundResponse), stats (DashboardStatsResponse). automaticShare and changedShare are 0 to 1 and null when there is nothing to divide by. A comment line is sent every 25 seconds to keep the connection open. Events are not stored: after reconnecting, load the queues again with GET /admin/moderation and GET /refunds.
// @Tags         dashboard
// @Produce      text/event-stream
// @Security     BearerAuth
// @Success      200  {object}  dto.StatsResponse  "Event stream; the schema is the data of the stats event"
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      403  {object}  httpx.ErrorResponse
// @Failure      500  {object}  httpx.ErrorResponse
// @Router       /admin/events [get]
func (h *Handler) events(w http.ResponseWriter, r *http.Request) {
	events, unsubscribe := h.service.Subscribe()
	defer unsubscribe()

	stats, err := h.service.Stats(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	if _, err := fmt.Fprintf(w, "retry: %d\n\n", retryMillis); err != nil {
		return
	}
	if !send(w, rc, Event{Name: EventStats, Data: toStatsResponse(stats)}) {
		return
	}

	keepAlive := time.NewTicker(keepAliveInterval)
	defer keepAlive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case e, ok := <-events:
			if !ok || !send(w, rc, e) {
				return
			}
		case <-keepAlive.C:
			if _, err := io.WriteString(w, ": keep-alive\n\n"); err != nil || rc.Flush() != nil {
				return
			}
		}
	}
}

func send(w io.Writer, rc *http.ResponseController, e Event) bool {
	data, err := json.Marshal(e.Data)
	if err != nil {
		slog.Error("encode dashboard event", "event", e.Name, "error", err)
		return true
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.Name, data); err != nil {
		return false
	}
	return rc.Flush() == nil
}
