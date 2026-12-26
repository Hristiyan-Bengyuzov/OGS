package user

import (
	"net/http"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/user/dto"

	"github.com/go-chi/chi/v5"
)

const (
	loginsPerMinute        = 10
	registrationsPerMinute = 5
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) AuthRoutes(r chi.Router) {
	r.With(httpx.LimitPerMinute(registrationsPerMinute)).Post("/register", h.register)
	r.With(httpx.LimitPerMinute(loginsPerMinute)).Post("/login", h.login)
	r.With(auth.RequireAuth).Post("/logout", h.logout)
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Use(auth.RequireAuth)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireRole(string(RoleAdministrator)))
		r.Get("/", h.list)
		r.Post("/", h.create)
	})
	r.Get("/{userId}", h.getByID)
	r.Put("/{userId}", h.update)
	r.Delete("/{userId}", h.delete)
	return r
}

// @Summary      Register
// @Description  Creates a new account with the customer role. E-mail addresses are unique and stored in lower case.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RegisterRequest  true  "New account"
// @Success      201   {object}  dto.UserResponse
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse  "A user with this e-mail already exists"
// @Failure      429   {object}  httpx.ErrorResponse  "More than 5 registrations a minute from one address"
// @Router       /register [post]
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	u, err := h.service.Register(r.Context(), req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toResponse(u))
}

// @Summary      Log in
// @Description  Returns a JWT to send as "Authorization: Bearer <token>" on later requests.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginRequest  true  "Credentials"
// @Success      200   {object}  dto.LoginResponse
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse  "Invalid e-mail or password"
// @Failure      429   {object}  httpx.ErrorResponse  "More than 10 login attempts a minute from one address"
// @Router       /login [post]
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	u, token, err := h.service.Login(r.Context(), req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toLoginResponse(u, token))
}

// @Summary      Log out
// @Description  Invalidates the token sent with this request.
// @Tags         auth
// @Security     BearerAuth
// @Success      204
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      500  {object}  httpx.ErrorResponse
// @Router       /logout [post]
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.FromContext(r.Context())
	if err := h.service.Logout(r.Context(), actor); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// @Summary      List users
// @Description  Administrators only. Returns a page of users. The text filters match any part of the value, ignoring case. Sorted by e-mail by default.
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        email      query     string  false  "Part of the e-mail address"
// @Param        firstName  query     string  false  "Part of the first name"
// @Param        lastName   query     string  false  "Part of the last name"
// @Param        role       query     string  false  "Role"                        Enums(customer, administrator)
// @Param        limit      query     int     false  "Number of users to return"   default(20)  minimum(1)  maximum(100)
// @Param        offset     query     int     false  "Number of users to skip"     default(0)   minimum(0)
// @Param        orderBy    query     string  false  "Field to order by"           default(email)  Enums(id, email, firstName, lastName, role, createdAt, updatedAt)
// @Param        order      query     string  false  "Sort direction"              default(asc)    Enums(asc, desc)
// @Success      200        {object}  dto.UserListResponse
// @Failure      400        {object}  httpx.ErrorResponse
// @Failure      401        {object}  httpx.ErrorResponse
// @Failure      403        {object}  httpx.ErrorResponse
// @Failure      500        {object}  httpx.ErrorResponse
// @Router       /users [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var filter dto.UserFilter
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

// @Summary      Get a user
// @Description  Users can get their own account; administrators can get any account.
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        userId  path      int  true  "User ID"
// @Success      200     {object}  dto.UserResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Router       /users/{userId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "userId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	u, err := h.service.GetByID(r.Context(), actor, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(u))
}

// @Summary      Create a user
// @Description  Administrators only. Creates a user with the chosen role. E-mail addresses are unique.
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateUserRequest  true  "User to create"
// @Success      201   {object}  dto.UserResponse
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse  "A user with this e-mail already exists"
// @Router       /users [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	u, err := h.service.Create(r.Context(), req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toResponse(u))
}

// @Summary      Update a user
// @Description  Users can update their own account; administrators can update any account. An empty password keeps the current one. An empty role keeps the current one; only administrators can change roles. The last administrator cannot lose the administrator role.
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        userId  path      int                    true  "User ID"
// @Param        body    body      dto.UpdateUserRequest  true  "New user data"
// @Success      200     {object}  dto.UserResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Failure      409     {object}  httpx.ErrorResponse  "E-mail taken, or the last administrator would lose the role"
// @Router       /users/{userId} [put]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "userId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.UpdateUserRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	u, err := h.service.Update(r.Context(), actor, id, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(u))
}

// @Summary      Delete a user
// @Description  Users can delete (deregister) their own account; administrators can delete any account. The last administrator cannot be deleted.
// @Tags         users
// @Security     BearerAuth
// @Param        userId  path  int  true  "User ID"
// @Success      204
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Failure      409     {object}  httpx.ErrorResponse  "The user is the last administrator"
// @Router       /users/{userId} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "userId")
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
