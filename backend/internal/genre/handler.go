package genre

import (
	"net/http"

	"ogs/internal/genre/dto"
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
	r.Get("/{genreId}", h.getByID)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireRole(string(user.RoleAdministrator)))
		r.Post("/", h.create)
		r.Put("/{genreId}", h.update)
		r.Delete("/{genreId}", h.delete)
	})
	return r
}

// @Summary      List genres
// @Description  Returns a page of genres. Sorted by name by default.
// @Tags         genres
// @Produce      json
// @Param        limit   query     int     false  "Number of genres to return"  default(20)  minimum(1)  maximum(100)
// @Param        offset  query     int     false  "Number of genres to skip"    default(0)   minimum(0)
// @Param        orderBy query     string  false  "Field to order by"           default(name)  Enums(id, name, createdAt, updatedAt)
// @Param        order   query     string  false  "Sort direction"              default(asc)   Enums(asc, desc)
// @Success      200     {object}  dto.GenreListResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      500     {object}  httpx.ErrorResponse
// @Router       /genres [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	page, err := h.service.List(r.Context(), opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toListResponse(page, opts))
}

// @Summary      Get a genre
// @Tags         genres
// @Produce      json
// @Param        genreId  path      int  true  "Genre ID"
// @Success      200      {object}  dto.GenreResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Router       /genres/{genreId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "genreId")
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

// @Summary      Create a genre
// @Description  Administrators only. Genre names are unique.
// @Tags         genres
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateGenreRequest  true  "Genre to create"
// @Success      201   {object}  dto.GenreResponse
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse  "A genre with this name already exists"
// @Router       /genres [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateGenreRequest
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

// @Summary      Update a genre
// @Description  Administrators only.
// @Tags         genres
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        genreId  path      int                     true  "Genre ID"
// @Param        body     body      dto.UpdateGenreRequest  true  "New genre data"
// @Success      200      {object}  dto.GenreResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      403      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Failure      409      {object}  httpx.ErrorResponse  "A genre with this name already exists"
// @Router       /genres/{genreId} [put]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "genreId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.UpdateGenreRequest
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

// @Summary      Delete a genre
// @Description  Administrators only. A genre that is still assigned to games cannot be deleted.
// @Tags         genres
// @Security     BearerAuth
// @Param        genreId  path  int  true  "Genre ID"
// @Success      204
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      403      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Failure      409      {object}  httpx.ErrorResponse  "The genre is assigned to games"
// @Router       /genres/{genreId} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "genreId")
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
