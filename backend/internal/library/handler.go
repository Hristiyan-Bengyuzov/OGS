package library

import (
	"mime"
	"net/http"
	"strings"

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
	r.Use(auth.RequireRole(string(user.RoleCustomer)))
	r.Get("/", h.list)
	r.Post("/{gameId}/download", h.download)
	return r
}

// @Summary      List my library
// @Description  Customers only. Returns the games the customer owns. Refunded games are left out. Games removed from the catalog stay in the library (inCatalog is false) and can still be downloaded. Sorted by acquiredAt by default.
// @Tags         library
// @Produce      json
// @Security     BearerAuth
// @Param        limit    query     int     false  "Number of entries to return"  default(20)  minimum(1)  maximum(100)
// @Param        offset   query     int     false  "Number of entries to skip"    default(0)   minimum(0)
// @Param        orderBy  query     string  false  "Field to order by"            default(acquiredAt)  Enums(id, acquiredAt, downloadCount)
// @Param        order    query     string  false  "Sort direction"               default(asc)         Enums(asc, desc)
// @Success      200      {object}  dto.LibraryListResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      403      {object}  httpx.ErrorResponse
// @Failure      500      {object}  httpx.ErrorResponse
// @Router       /library [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	page, err := h.service.List(r.Context(), actor, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toListResponse(page, opts, h.service.CoverURL))
}

// @Summary      Download an owned game
// @Description  Customers only. Streams the game file after checking that the customer owns the game and it was not refunded. The first request and each download that starts at the first byte add one to downloadCount; resuming later with a Range header (206 Partial Content) does not. The ETag is the file's SHA-256 checksum, so If-Range works for resuming.
// @Tags         library
// @Produce      application/octet-stream
// @Security     BearerAuth
// @Param        gameId  path      int     true   "Game ID"
// @Param        Range   header    string  false  "Byte range to resume a download, e.g. bytes=1048576-"
// @Success      200     {file}    file
// @Success      206     {file}    file
// @Header       200     {string}  Content-Disposition  "attachment; filename=\"portal2-setup.zip\""
// @Header       200     {string}  ETag                 "\"<sha256 checksum>\""
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse  "Not a customer, or the game was refunded"
// @Failure      404     {object}  httpx.ErrorResponse  "The game is not in the library, or has no file"
// @Failure      416     "The requested range is not satisfiable"
// @Router       /library/{gameId}/download [post]
func (h *Handler) download(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.ParamID(r, "gameId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	d, err := h.service.Download(r.Context(), actor, gameID, startsAtFirstByte(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	defer d.Body.Close()

	w.Header().Set("Content-Type", d.ContentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": d.FileName}))
	w.Header().Set("ETag", `"`+d.Checksum+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeContent(w, r, d.FileName, d.ModTime, d.Body)
}

func startsAtFirstByte(r *http.Request) bool {
	rng := strings.TrimSpace(r.Header.Get("Range"))
	return rng == "" || strings.HasPrefix(strings.ReplaceAll(rng, " ", ""), "bytes=0-")
}
