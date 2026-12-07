package review

import (
	"net/http"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/review/dto"
	"ogs/internal/user"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GameRoutes(r chi.Router) {
	r.Get("/games/{gameId}/reviews", h.listByGame)
	r.With(auth.RequireRole(string(user.RoleCustomer))).Post("/games/{gameId}/reviews", h.create)
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{reviewId}", h.getByID)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)
		r.Put("/{reviewId}", h.update)
		r.Delete("/{reviewId}", h.delete)
	})
	return r
}

// @Summary      List reviews of a game
// @Description  Returns a page of the game's visible reviews with the average rating (1 to 5) and the average sentiment (0 very negative to 4 very positive) of all of them. The averages are null when there is nothing to average. Hidden reviews are left out. status is null except on the caller's own reviews and for administrators. Sorted by creation time, oldest first, by default.
// @Tags         reviews
// @Produce      json
// @Param        gameId   path      int     true   "Game ID"
// @Param        limit    query     int     false  "Number of reviews to return"  default(20)  minimum(1)  maximum(100)
// @Param        offset   query     int     false  "Number of reviews to skip"    default(0)   minimum(0)
// @Param        orderBy  query     string  false  "Field to order by"            default(createdAt)  Enums(id, rating, createdAt, updatedAt)
// @Param        order    query     string  false  "Sort direction"               default(asc)        Enums(asc, desc)
// @Success      200      {object}  dto.ReviewListResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Failure      500      {object}  httpx.ErrorResponse
// @Router       /games/{gameId}/reviews [get]
func (h *Handler) listByGame(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.ParamID(r, "gameId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	reviews, err := h.service.ListByGame(r.Context(), gameID, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	viewer, _ := auth.FromContext(r.Context())
	httpx.JSON(w, http.StatusOK, toListResponse(reviews, opts, viewer))
}

// @Summary      Review a game
// @Description  Customers who own the game only, one review per game. The text is checked for abuse: a clean review is published, a clearly abusive one is hidden, and an uncertain one is flagged (visible, but waiting for an administrator). When the check is not available the review is flagged.
// @Tags         reviews
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        gameId  path      int                      true  "Game ID"
// @Param        body    body      dto.CreateReviewRequest  true  "Review to create"
// @Success      201     {object}  dto.ReviewResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse  "Not a customer, or the customer does not own the game"
// @Failure      404     {object}  httpx.ErrorResponse
// @Failure      409     {object}  httpx.ErrorResponse  "The customer has already reviewed this game"
// @Router       /games/{gameId}/reviews [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.ParamID(r, "gameId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.CreateReviewRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	rv, err := h.service.Create(r.Context(), actor, gameID, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toResponse(rv, actor))
}

// @Summary      Get a review
// @Description  A hidden review is returned only to its author and to administrators. status is null for everyone else.
// @Tags         reviews
// @Produce      json
// @Param        reviewId  path      int  true  "Review ID"
// @Success      200       {object}  dto.ReviewResponse
// @Failure      400       {object}  httpx.ErrorResponse
// @Failure      404       {object}  httpx.ErrorResponse
// @Router       /reviews/{reviewId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "reviewId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	viewer, _ := auth.FromContext(r.Context())
	rv, err := h.service.GetByID(r.Context(), viewer, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(rv, viewer))
}

// @Summary      Update a review
// @Description  The author or an administrator only. Replaces the rating and the text. A changed text is checked for abuse again and the author's review gets a new status, except that a review hidden by an administrator stays hidden. An administrator's edit never changes the status.
// @Tags         reviews
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        reviewId  path      int                      true  "Review ID"
// @Param        body      body      dto.UpdateReviewRequest  true  "New review data"
// @Success      200       {object}  dto.ReviewResponse
// @Failure      400       {object}  httpx.ErrorResponse
// @Failure      401       {object}  httpx.ErrorResponse
// @Failure      403       {object}  httpx.ErrorResponse
// @Failure      404       {object}  httpx.ErrorResponse
// @Failure      409       {object}  httpx.ErrorResponse  "The review was changed at the same time"
// @Router       /reviews/{reviewId} [put]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "reviewId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.UpdateReviewRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	rv, err := h.service.Update(r.Context(), actor, id, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(rv, actor))
}

// @Summary      Delete a review
// @Description  The author or an administrator only.
// @Tags         reviews
// @Security     BearerAuth
// @Param        reviewId  path  int  true  "Review ID"
// @Success      204
// @Failure      400       {object}  httpx.ErrorResponse
// @Failure      401       {object}  httpx.ErrorResponse
// @Failure      403       {object}  httpx.ErrorResponse
// @Failure      404       {object}  httpx.ErrorResponse
// @Router       /reviews/{reviewId} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "reviewId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	if err := h.service.Delete(r.Context(), actor, id); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}
