package guide

import (
	"net/http"

	"ogs/internal/guide/dto"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/storage"
	"ogs/internal/user"

	"github.com/go-chi/chi/v5"
)

const shareLinksPerMinute = 30

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GameRoutes(r chi.Router) {
	r.Get("/games/{gameId}/guides", h.listByGame)
	r.With(auth.RequireRole(string(user.RoleCustomer))).Post("/games/{gameId}/guides", h.create)
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{guideId}", h.getByID)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)
		r.With(httpx.LimitPerMinute(shareLinksPerMinute)).Get("/video-link", h.followShareLink)
		r.Put("/{guideId}", h.update)
		r.Delete("/{guideId}", h.delete)
		r.Post("/{guideId}/sections", h.createSection)
		r.Put("/{guideId}/sections/{sectionId}", h.updateSection)
		r.Delete("/{guideId}/sections/{sectionId}", h.deleteSection)
		r.Post("/{guideId}/sections/{sectionId}/images", h.uploadImage)
		r.Put("/{guideId}/sections/{sectionId}/images/{imageId}", h.moveImage)
		r.Delete("/{guideId}/sections/{sectionId}/images/{imageId}", h.deleteImage)
		r.Put("/{guideId}/vote", h.vote)
		r.Delete("/{guideId}/vote", h.unvote)
	})
	return r
}

// @Summary      List guides of a game
// @Description  Returns a page of the game's guides with their author, view count and votes, without their sections. helpfulness is the number of helpful votes minus the number of not helpful votes. Sorted by creation time, oldest first, by default; use orderBy=createdAt, helpfulness or viewCount with order=desc for the newest, most helpful or most viewed first.
// @Tags         guides
// @Produce      json
// @Param        gameId    path      int     true   "Game ID"
// @Param        category  query     string  false  "Only guides of this category"  Enums(walkthrough, basics, achievements, characters, maps, secrets, multiplayer, technical, other)
// @Param        limit     query     int     false  "Number of guides to return"    default(20)  minimum(1)  maximum(100)
// @Param        offset    query     int     false  "Number of guides to skip"      default(0)   minimum(0)
// @Param        orderBy   query     string  false  "Field to order by"             default(createdAt)  Enums(id, title, viewCount, helpfulness, createdAt, updatedAt)
// @Param        order     query     string  false  "Sort direction"                default(asc)        Enums(asc, desc)
// @Success      200       {object}  dto.GuideListResponse
// @Failure      400       {object}  httpx.ErrorResponse
// @Failure      404       {object}  httpx.ErrorResponse
// @Failure      500       {object}  httpx.ErrorResponse
// @Router       /games/{gameId}/guides [get]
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

	var filter dto.GuideFilter
	if err := httpx.DecodeQuery(r, &filter); err != nil {
		httpx.Error(w, r, err)
		return
	}

	l, err := h.service.ListByGame(r.Context(), gameID, filter, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toListResponse(l, opts))
}

// @Summary      Write a guide
// @Description  Customers who own the game only. A customer can write several guides for the same game. The guide is published at once, without sections; add them with POST /guides/{guideId}/sections.
// @Tags         guides
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        gameId  path      int                     true  "Game ID"
// @Param        body    body      dto.CreateGuideRequest  true  "Guide to create"
// @Success      201     {object}  dto.GuideResponse
// @Failure      400     {object}  httpx.ErrorResponse
// @Failure      401     {object}  httpx.ErrorResponse
// @Failure      403     {object}  httpx.ErrorResponse  "Not a customer, or the customer does not own the game"
// @Failure      404     {object}  httpx.ErrorResponse
// @Router       /games/{gameId}/guides [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.ParamID(r, "gameId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.CreateGuideRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	d, err := h.service.Create(r.Context(), actor, gameID, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toResponse(d, h.service.ImageURL))
}

// @Summary      Read a guide
// @Description  Returns the guide with its sections and images in order (by position, then id) and its votes, and adds one to its view count. myVote is the caller's own vote (true helpful, false not helpful), or null without a token or a vote.
// @Tags         guides
// @Produce      json
// @Param        guideId  path      int  true  "Guide ID"
// @Success      200      {object}  dto.GuideResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Router       /guides/{guideId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "guideId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	viewer, _ := auth.FromContext(r.Context())
	d, err := h.service.Read(r.Context(), viewer, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(d, h.service.ImageURL))
}

// @Summary      Follow a share link
// @Description  The Share buttons of TikTok, Facebook and Instagram give short links that do not say which video they are for. Returns the address that such a link leads to. Logged-in users only, 30 links a minute.
// @Tags         guides
// @Produce      json
// @Security     BearerAuth
// @Param        url  query     string  true  "Share link"
// @Success      200  {object}  dto.VideoLinkResponse
// @Failure      400  {object}  httpx.ErrorResponse  "Not a share link of these websites"
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse  "The link leads nowhere"
// @Failure      429  {object}  httpx.ErrorResponse
// @Failure      503  {object}  httpx.ErrorResponse  "The website does not answer"
// @Router       /guides/video-link [get]
func (h *Handler) followShareLink(w http.ResponseWriter, r *http.Request) {
	var query dto.VideoLinkQuery
	if err := httpx.DecodeQuery(r, &query); err != nil {
		httpx.Error(w, r, err)
		return
	}

	url, err := h.service.FollowShareLink(r.Context(), query.URL)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, dto.VideoLinkResponse{URL: url})
}

// @Summary      Update a guide
// @Description  The author only. Replaces the title and the category.
// @Tags         guides
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        guideId  path      int                     true  "Guide ID"
// @Param        body     body      dto.UpdateGuideRequest  true  "New title and category"
// @Success      200      {object}  dto.GuideResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      403      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Router       /guides/{guideId} [put]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "guideId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.UpdateGuideRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	d, err := h.service.Update(r.Context(), actor, id, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(d, h.service.ImageURL))
}

// @Summary      Delete a guide
// @Description  The author or an administrator only. Deletes the guide with its sections, images and votes; the images are also deleted from storage.
// @Tags         guides
// @Security     BearerAuth
// @Param        guideId  path  int  true  "Guide ID"
// @Success      204
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      403      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Router       /guides/{guideId} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "guideId")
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

// @Summary      Add a section
// @Description  The author only. body is Markdown and is stored exactly as sent. Without position the section is added at the end. Positions do not have to be unique; sections with the same position are ordered by id.
// @Tags         guides
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        guideId  path      int                       true  "Guide ID"
// @Param        body     body      dto.CreateSectionRequest  true  "Section to add"
// @Success      201      {object}  dto.SectionResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      403      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Router       /guides/{guideId}/sections [post]
func (h *Handler) createSection(w http.ResponseWriter, r *http.Request) {
	guideID, err := httpx.ParamID(r, "guideId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.CreateSectionRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	sec, err := h.service.CreateSection(r.Context(), actor, guideID, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toSectionResponse(sec, h.service.ImageURL))
}

// @Summary      Update a section
// @Description  The author only. Replaces the title, the Markdown body and the position; send a new position to reorder the sections.
// @Tags         guides
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        guideId    path      int                       true  "Guide ID"
// @Param        sectionId  path      int                       true  "Section ID"
// @Param        body       body      dto.UpdateSectionRequest  true  "New section data"
// @Success      200        {object}  dto.SectionResponse
// @Failure      400        {object}  httpx.ErrorResponse
// @Failure      401        {object}  httpx.ErrorResponse
// @Failure      403        {object}  httpx.ErrorResponse
// @Failure      404        {object}  httpx.ErrorResponse
// @Router       /guides/{guideId}/sections/{sectionId} [put]
func (h *Handler) updateSection(w http.ResponseWriter, r *http.Request) {
	guideID, sectionID, ok := sectionParams(w, r)
	if !ok {
		return
	}

	var req dto.UpdateSectionRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	sec, err := h.service.UpdateSection(r.Context(), actor, guideID, sectionID, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toSectionResponse(sec, h.service.ImageURL))
}

// @Summary      Delete a section
// @Description  The author only. Deletes the section with its images; the images are also deleted from storage.
// @Tags         guides
// @Security     BearerAuth
// @Param        guideId    path  int  true  "Guide ID"
// @Param        sectionId  path  int  true  "Section ID"
// @Success      204
// @Failure      400        {object}  httpx.ErrorResponse
// @Failure      401        {object}  httpx.ErrorResponse
// @Failure      403        {object}  httpx.ErrorResponse
// @Failure      404        {object}  httpx.ErrorResponse
// @Router       /guides/{guideId}/sections/{sectionId} [delete]
func (h *Handler) deleteSection(w http.ResponseWriter, r *http.Request) {
	guideID, sectionID, ok := sectionParams(w, r)
	if !ok {
		return
	}

	actor, _ := auth.FromContext(r.Context())
	if err := h.service.DeleteSection(r.Context(), actor, guideID, sectionID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// @Summary      Upload an image to a section
// @Description  The author only. Accepts JPEG, PNG, WebP or GIF up to 5 MB; the type is detected from the file content. The image is added at the end of the section, stored in the public bucket and returned with its url.
// @Tags         guides
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        guideId    path      int   true  "Guide ID"
// @Param        sectionId  path      int   true  "Section ID"
// @Param        image      formData  file  true  "Image"
// @Success      201        {object}  dto.ImageResponse
// @Failure      400        {object}  httpx.ErrorResponse
// @Failure      401        {object}  httpx.ErrorResponse
// @Failure      403        {object}  httpx.ErrorResponse
// @Failure      404        {object}  httpx.ErrorResponse
// @Router       /guides/{guideId}/sections/{sectionId}/images [post]
func (h *Handler) uploadImage(w http.ResponseWriter, r *http.Request) {
	guideID, sectionID, ok := sectionParams(w, r)
	if !ok {
		return
	}

	actor, _ := auth.FromContext(r.Context())
	if err := h.service.CheckSection(r.Context(), actor, guideID, sectionID); err != nil {
		httpx.Error(w, r, err)
		return
	}

	f, err := httpx.FormFile(w, r, "image", MaxImageBytes)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	defer f.Close()

	img, err := h.service.AddImage(r.Context(), actor, guideID, sectionID, storage.Upload{Body: f, FileName: f.Name, Size: f.Size, ContentType: f.ContentType})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toImageResponse(img, h.service.ImageURL))
}

// @Summary      Move an image
// @Description  The author only. Sets the position of the image inside its section, to reorder the images.
// @Tags         guides
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        guideId    path      int                   true  "Guide ID"
// @Param        sectionId  path      int                   true  "Section ID"
// @Param        imageId    path      int                   true  "Image ID"
// @Param        body       body      dto.MoveImageRequest  true  "New position"
// @Success      200        {object}  dto.ImageResponse
// @Failure      400        {object}  httpx.ErrorResponse
// @Failure      401        {object}  httpx.ErrorResponse
// @Failure      403        {object}  httpx.ErrorResponse
// @Failure      404        {object}  httpx.ErrorResponse
// @Router       /guides/{guideId}/sections/{sectionId}/images/{imageId} [put]
func (h *Handler) moveImage(w http.ResponseWriter, r *http.Request) {
	guideID, sectionID, imageID, ok := imageParams(w, r)
	if !ok {
		return
	}

	var req dto.MoveImageRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	img, err := h.service.MoveImage(r.Context(), actor, guideID, sectionID, imageID, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toImageResponse(img, h.service.ImageURL))
}

// @Summary      Delete an image
// @Description  The author only. Deletes the image from the section and from storage.
// @Tags         guides
// @Security     BearerAuth
// @Param        guideId    path  int  true  "Guide ID"
// @Param        sectionId  path  int  true  "Section ID"
// @Param        imageId    path  int  true  "Image ID"
// @Success      204
// @Failure      400        {object}  httpx.ErrorResponse
// @Failure      401        {object}  httpx.ErrorResponse
// @Failure      403        {object}  httpx.ErrorResponse
// @Failure      404        {object}  httpx.ErrorResponse
// @Router       /guides/{guideId}/sections/{sectionId}/images/{imageId} [delete]
func (h *Handler) deleteImage(w http.ResponseWriter, r *http.Request) {
	guideID, sectionID, imageID, ok := imageParams(w, r)
	if !ok {
		return
	}

	actor, _ := auth.FromContext(r.Context())
	if err := h.service.DeleteImage(r.Context(), actor, guideID, sectionID, imageID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// @Summary      Vote on a guide
// @Description  Any logged-in user except the author. Creates the caller's vote or changes it: helpful true is a thumbs up, false a thumbs down. One vote per user and guide.
// @Tags         guides
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        guideId  path      int              true  "Guide ID"
// @Param        body     body      dto.VoteRequest  true  "Vote"
// @Success      200      {object}  dto.VotesResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      403      {object}  httpx.ErrorResponse  "The caller wrote the guide"
// @Failure      404      {object}  httpx.ErrorResponse
// @Router       /guides/{guideId}/vote [put]
func (h *Handler) vote(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "guideId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.VoteRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	votes, err := h.service.Vote(r.Context(), actor, id, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toVotesResponse(id, votes))
}

// @Summary      Remove a vote
// @Description  Removes the caller's vote from the guide.
// @Tags         guides
// @Security     BearerAuth
// @Param        guideId  path  int  true  "Guide ID"
// @Success      204
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse  "The guide does not exist, or the caller has not voted on it"
// @Router       /guides/{guideId}/vote [delete]
func (h *Handler) unvote(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "guideId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	if err := h.service.Unvote(r.Context(), actor, id); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

func sectionParams(w http.ResponseWriter, r *http.Request) (guideID, sectionID uint, ok bool) {
	guideID, err := httpx.ParamID(r, "guideId")
	if err == nil {
		sectionID, err = httpx.ParamID(r, "sectionId")
	}
	if err != nil {
		httpx.Error(w, r, err)
		return 0, 0, false
	}
	return guideID, sectionID, true
}

func imageParams(w http.ResponseWriter, r *http.Request) (guideID, sectionID, imageID uint, ok bool) {
	guideID, sectionID, ok = sectionParams(w, r)
	if !ok {
		return 0, 0, 0, false
	}
	imageID, err := httpx.ParamID(r, "imageId")
	if err != nil {
		httpx.Error(w, r, err)
		return 0, 0, 0, false
	}
	return guideID, sectionID, imageID, true
}
