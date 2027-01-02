package game

import (
	"net/http"

	"ogs/internal/game/dto"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/storage"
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
		r.Put("/{gameId}/cover", h.uploadCover)
		r.Put("/{gameId}/file", h.uploadFile)
		r.Post("/{gameId}/suggest-genres", h.suggestGenres)
	})
	return r
}

func (h *Handler) PublisherRoutes(r chi.Router) {
	r.Get("/publishers/{publisherId}/games", h.listByPublisher)
}

// @Summary      List games
// @Description  Returns a page of games with their publisher and genres. The search matches any part of the title, ignoring case. Prices are in cents. releasedFrom and releasedTo are both inclusive; releasedTo must not be before releasedFrom. averageRating (1 to 5), averageSentiment (0 to 4) and reviewCount cover the reviews that are not hidden; the averages are null when there is nothing to average, games without reviews sort as rating 0, and games without a sentiment sort below the most negative one. Sorted by title by default.
// @Tags         games
// @Produce      json
// @Param        search        query     string  false  "Part of the title"
// @Param        publisherId   query     int     false  "Only games of this publisher"                  minimum(1)
// @Param        genreId       query     int     false  "Only games that have this genre"               minimum(1)
// @Param        minPrice      query     int     false  "Lowest price in cents"                         minimum(0)
// @Param        maxPrice      query     int     false  "Highest price in cents"                        minimum(0)
// @Param        releasedFrom  query     string  false  "Released on or after this date (YYYY-MM-DD)"   format(date)
// @Param        releasedTo    query     string  false  "Released on or before this date (YYYY-MM-DD)"  format(date)
// @Param        limit         query     int     false  "Number of games to return"                     default(20)  minimum(1)  maximum(100)
// @Param        offset        query     int     false  "Number of games to skip"                       default(0)   minimum(0)
// @Param        orderBy       query     string  false  "Field to order by"                             default(title)  Enums(id, title, price, rating, sentiment, releaseDate, createdAt, updatedAt)
// @Param        order         query     string  false  "Sort direction"                                default(asc)    Enums(asc, desc)
// @Success      200           {object}  dto.GameListResponse
// @Failure      400           {object}  httpx.ErrorResponse
// @Failure      500           {object}  httpx.ErrorResponse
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
	httpx.JSON(w, http.StatusOK, toListResponse(page, opts, h.service.CoverURL))
}

// @Summary      List the games of a publisher
// @Description  Returns a page of the publisher's games with their publisher and genres. Sorted by title by default.
// @Tags         games
// @Produce      json
// @Param        publisherId  path      int     true   "Publisher ID"
// @Param        limit        query     int     false  "Number of games to return"  default(20)  minimum(1)  maximum(100)
// @Param        offset       query     int     false  "Number of games to skip"    default(0)   minimum(0)
// @Param        orderBy      query     string  false  "Field to order by"          default(title)  Enums(id, title, price, rating, sentiment, releaseDate, createdAt, updatedAt)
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
	httpx.JSON(w, http.StatusOK, toListResponse(page, opts, h.service.CoverURL))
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
	httpx.JSON(w, http.StatusOK, toResponse(g, h.service.CoverURL))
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
	httpx.JSON(w, http.StatusCreated, toResponse(g, h.service.CoverURL))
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
	httpx.JSON(w, http.StatusOK, toResponse(g, h.service.CoverURL))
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

// @Summary      Upload the cover image
// @Description  Administrators only. Replaces the cover of the game. Accepts JPEG, PNG or WebP up to 5 MB; the type is detected from the file content. The image is stored in the public bucket and returned as coverUrl.
// @Tags         games
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        gameId  path      int   true  "Game ID"
// @Param        cover   formData  file  true  "Cover image"
// @Success      200     {object}  dto.GameResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Failure      409     {object}  httpx.ErrorResponse  "Another upload finished at the same time"
// @Router       /games/{gameId}/cover [put]
func (h *Handler) uploadCover(w http.ResponseWriter, r *http.Request) {
	id, ok := h.uploadTarget(w, r)
	if !ok {
		return
	}

	f, err := httpx.FormFile(w, r, "cover", MaxCoverBytes)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	defer f.Close()

	g, err := h.service.SetCover(r.Context(), id, storage.Upload{Body: f, FileName: f.Name, Size: f.Size, ContentType: f.ContentType})
	h.respondUpload(w, r, g, err)
}

// @Summary      Upload the game file
// @Description  Administrators only. Replaces the downloadable file of the game, up to 4 GB. The file is streamed to the private bucket while it is uploaded; the first form part named file is used. Its name, size and SHA-256 checksum are returned in file. Customers download it only through their library.
// @Tags         games
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        gameId  path      int   true  "Game ID"
// @Param        file    formData  file  true  "Game file"
// @Success      200     {object}  dto.GameResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Failure      409     {object}  httpx.ErrorResponse  "Another upload finished at the same time"
// @Router       /games/{gameId}/file [put]
func (h *Handler) uploadFile(w http.ResponseWriter, r *http.Request) {
	id, ok := h.uploadTarget(w, r)
	if !ok {
		return
	}

	f, err := httpx.StreamFile(w, r, "file", MaxFileBytes)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	defer f.Close()

	g, err := h.service.SetFile(r.Context(), id, storage.Upload{Body: f, FileName: f.Name, Size: -1, ContentType: f.ContentType})
	h.respondUpload(w, r, g, err)
}

// @Summary      Suggest genres for a game
// @Description  Administrators only. Jev reads the title and description of the game and gives every genre the probability that the game belongs to it, most likely first. Genres with a probability of at least threshold are suggested; assigned tells whether the game already has the genre. Nothing is saved: send the chosen genreIds with PUT /games/{gameId}. When Jev cannot be reached or is not configured, available is false and suggestions is empty.
// @Tags         games
// @Produce      json
// @Security     BearerAuth
// @Param        gameId  path      int  true  "Game ID"
// @Success      200     {object}  dto.GenreSuggestionsResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse
// @Failure      404     {object}  httpx.ErrorResponse
// @Failure      409     {object}  httpx.ErrorResponse  "The game has no description"
// @Router       /games/{gameId}/suggest-genres [post]
func (h *Handler) suggestGenres(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "gameId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	s, err := h.service.SuggestGenres(r.Context(), id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toSuggestionsResponse(id, s))
}

func (h *Handler) uploadTarget(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, err := httpx.ParamID(r, "gameId")
	if err == nil {
		_, err = h.service.GetByID(r.Context(), id)
	}
	if err != nil {
		httpx.Error(w, r, err)
		return 0, false
	}
	return id, true
}

func (h *Handler) respondUpload(w http.ResponseWriter, r *http.Request, g *Game, err error) {
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(g, h.service.CoverURL))
}
