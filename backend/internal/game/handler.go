package game

import (
	"net/http"

	"ogs/internal/game/dto"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/user"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Get("/{gameId}", h.getByID)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireRole(string(user.RoleAdministrator)))
		r.Post("/", h.create)
		r.Put("/{gameId}", h.update)
		r.Delete("/{gameId}", h.delete)
	})
	return r
}

func (h *Handler) PublisherRoutes(r chi.Router) {
	r.Get("/publishers/{publisherId}/games", h.listByPublisher)
}

// @Summary      List games
// @Description  Returns a page of games with their publisher and genres. The search matches any part of the title, ignoring case. Prices are in cents. Sorted by title by default.
// @Tags         games
// @Produce      json
// @Param        search       query     string  false  "Part of the title"
// @Param        publisherId  query     int     false  "Only games of this publisher"            minimum(1)
// @Param        genreId      query     int     false  "Only games that have this genre"         minimum(1)
// @Param        minPrice     query     int     false  "Lowest price in cents"                   minimum(0)
// @Param        maxPrice     query     int     false  "Highest price in cents"                  minimum(0)
// @Param        limit        query     int     false  "Number of games to return"               default(20)  minimum(1)  maximum(100)
// @Param        offset       query     int     false  "Number of games to skip"                 default(0)   minimum(0)
// @Param        orderBy      query     string  false  "Field to order by"                       default(title)  Enums(id, title, price, releaseDate, createdAt, updatedAt)
// @Param        order        query     string  false  "Sort direction"                          default(asc)    Enums(asc, desc)
// @Success      200          {object}  dto.GameListResponse
// @Failure      400          {object}  httpx.ErrorResponse
// @Failure      500          {object}  httpx.ErrorResponse
// @Router       /games [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var filter dto.GameFilter
	if err := httpx.DecodeQuery(r, &filter); err != nil {
		httpx.Error(w, r, err)
		return
	}

	page, err := h.service.List(r.Context(), filter, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toListResponse(page, opts))
}

// @Summary      List the games of a publisher
// @Description  Returns a page of the publisher's games with their publisher and genres. Sorted by title by default.
// @Tags         games
// @Produce      json
// @Param        publisherId  path      int     true   "Publisher ID"
// @Param        limit        query     int     false  "Number of games to return"  default(20)  minimum(1)  maximum(100)
// @Param        offset       query     int     false  "Number of games to skip"    default(0)   minimum(0)
// @Param        orderBy      query     string  false  "Field to order by"          default(title)  Enums(id, title, price, releaseDate, createdAt, updatedAt)
// @Param        order        query     string  false  "Sort direction"             default(asc)    Enums(asc, desc)
// @Success      200          {object}  dto.GameListResponse
// @Failure      400          {object}  httpx.ErrorResponse
// @Failure      404          {object}  httpx.ErrorResponse  "Publisher not found"
// @Failure      500          {object}  httpx.ErrorResponse
// @Router       /publishers/{publisherId}/games [get]
func (h *Handler) listByPublisher(w http.ResponseWriter, r *http.Request) {
	publisherID, err := httpx.ParamID(r, "publisherId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	page, err := h.service.ListByPublisher(r.Context(), publisherID, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toListResponse(page, opts))
}

// @Summary      Get a game
// @Tags         games
// @Produce      json
// @Param        gameId  path      int  true  "Game ID"
// @Success      200     {object}  dto.GameResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Router       /games/{gameId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "gameId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	g, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(g))
}

// @Summary      Create a game
// @Description  Administrators only. The price is in cents. The currency defaults to USD. The publisher and every genre must exist.
// @Tags         games
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateGameRequest  true  "Game to create"
// @Success      201   {object}  dto.GameResponse
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Router       /games [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateGameRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	g, err := h.service.Create(r.Context(), req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toResponse(g))
}

// @Summary      Update a game
// @Description  Administrators only. Replaces all fields of the game, including its genres.
// @Tags         games
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        gameId  path      int                    true  "Game ID"
// @Param        body    body      dto.UpdateGameRequest  true  "New game data"
// @Success      200     {object}  dto.GameResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Router       /games/{gameId} [put]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "gameId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.UpdateGameRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	g, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(g))
}

// @Summary      Delete a game
// @Description  Administrators only. The game is removed from the catalog; orders and libraries that contain it are kept.
// @Tags         games
// @Security     BearerAuth
// @Param        gameId  path  int  true  "Game ID"
// @Success      204
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Router       /games/{gameId} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "gameId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}
