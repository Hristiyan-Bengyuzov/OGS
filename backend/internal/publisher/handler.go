package publisher

import (
	"net/http"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/publisher/dto"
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
	r.Get("/{publisherId}", h.getByID)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireRole(string(user.RoleAdministrator)))
		r.Post("/", h.create)
		r.Put("/{publisherId}", h.update)
		r.Delete("/{publisherId}", h.delete)
	})
	return r
}

// @Summary      List publishers
// @Description  Returns a page of publishers. Sorted by name by default.
// @Tags         publishers
// @Produce      json
// @Param        limit   query     int     false  "Number of publishers to return"  default(20)  minimum(1)  maximum(100)
// @Param        offset  query     int     false  "Number of publishers to skip"    default(0)   minimum(0)
// @Param        orderBy query     string  false  "Field to order by"               default(name)  Enums(id, name, createdAt, updatedAt)
// @Param        order   query     string  false  "Sort direction"                  default(asc)   Enums(asc, desc)
// @Success      200     {object}  dto.PublisherListResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      500     {object}  httpx.ErrorResponse
// @Router       /publishers [get]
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

// @Summary      Get a publisher
// @Tags         publishers
// @Produce      json
// @Param        publisherId  path      int  true  "Publisher ID"
// @Success      200          {object}  dto.PublisherResponse
// @Failure      400          {object}  httpx.ErrorResponse
// @Failure      404          {object}  httpx.ErrorResponse
// @Router       /publishers/{publisherId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "publisherId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	p, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(p))
}

// @Summary      Create a publisher
// @Description  Administrators only. Publisher names are unique.
// @Tags         publishers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreatePublisherRequest  true  "Publisher to create"
// @Success      201   {object}  dto.PublisherResponse
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse  "A publisher with this name already exists"
// @Router       /publishers [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePublisherRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	p, err := h.service.Create(r.Context(), req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toResponse(p))
}

// @Summary      Update a publisher
// @Description  Administrators only. Replaces all fields of the publisher.
// @Tags         publishers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        publisherId  path      int                         true  "Publisher ID"
// @Param        body         body      dto.UpdatePublisherRequest  true  "New publisher data"
// @Success      200          {object}  dto.PublisherResponse
// @Failure      400          {object}  httpx.ErrorResponse
// @Failure      401          {object}  httpx.ErrorResponse
// @Failure      403          {object}  httpx.ErrorResponse
// @Failure      404          {object}  httpx.ErrorResponse
// @Failure      409          {object}  httpx.ErrorResponse  "A publisher with this name already exists"
// @Router       /publishers/{publisherId} [put]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "publisherId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.UpdatePublisherRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	p, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(p))
}

// @Summary      Delete a publisher
// @Description  Administrators only. A publisher that still has games cannot be deleted.
// @Tags         publishers
// @Security     BearerAuth
// @Param        publisherId  path  int  true  "Publisher ID"
// @Success      204
// @Failure      400          {object}  httpx.ErrorResponse
// @Failure      401          {object}  httpx.ErrorResponse
// @Failure      403          {object}  httpx.ErrorResponse
// @Failure      404          {object}  httpx.ErrorResponse
// @Failure      409          {object}  httpx.ErrorResponse  "The publisher still has games"
// @Router       /publishers/{publisherId} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "publisherId")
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
