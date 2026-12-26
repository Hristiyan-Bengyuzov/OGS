package httpserver

import (
	"net/http"

	_ "ogs/docs/swagger"
	"ogs/internal/dashboard"
	"ogs/internal/game"
	"ogs/internal/genre"
	"ogs/internal/guide"
	"ogs/internal/library"
	"ogs/internal/order"
	"ogs/internal/platform/httpx"
	"ogs/internal/publisher"
	"ogs/internal/receipt"
	"ogs/internal/refund"
	"ogs/internal/review"
	"ogs/internal/user"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Handlers struct {
	Health     *Health
	Dashboard  *dashboard.Handler
	Library    *library.Handler
	Games      *game.Handler
	Genres     *genre.Handler
	Guides     *guide.Handler
	Orders     *order.Handler
	Publishers *publisher.Handler
	Receipts   *receipt.Handler
	Refunds    *refund.Handler
	Reviews    *review.Handler
	Users      *user.Handler
}

func NewRouter(trustedProxies []string, authenticate func(http.Handler) http.Handler, h Handlers) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, clientIP(trustedProxies), requestLogger, recoverer)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusNotFound, httpx.ErrorResponse{Error: "route not found"})
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusMethodNotAllowed, httpx.ErrorResponse{Error: "method not allowed"})
	})

	r.Get(livenessPath, h.Health.live)
	r.Get(readinessPath, h.Health.ready)

	r.Get("/swagger", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently).ServeHTTP)
	r.Get("/swagger/*", httpSwagger.Handler())

	r.Route("/api", func(r chi.Router) {
		r.Use(authenticate)
		h.Users.AuthRoutes(r)
		r.Mount("/users", h.Users.Routes())
		r.Mount("/genres", h.Genres.Routes())
		r.Mount("/publishers", h.Publishers.Routes())
		h.Games.PublisherRoutes(r)
		h.Reviews.GameRoutes(r)
		h.Guides.GameRoutes(r)
		r.Mount("/games", h.Games.Routes())
		r.Mount("/reviews", h.Reviews.Routes())
		r.Mount("/guides", h.Guides.Routes())
		r.Mount("/admin/moderation", h.Reviews.ModerationRoutes())
		r.Mount("/admin/events", h.Dashboard.Routes())
		h.Orders.WebhookRoutes(r)
		r.Mount("/orders", h.Orders.Routes())
		r.Mount("/receipts", h.Receipts.Routes())
		r.Mount("/refunds", h.Refunds.Routes())
		r.Mount("/library", h.Library.Routes())
	})
	return r
}
