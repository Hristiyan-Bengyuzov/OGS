package refund

import (
	"net/http"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/refund/dto"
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
	r.Use(auth.RequireAuth)
	r.Get("/", h.list)
	r.With(auth.RequireRole(string(user.RoleCustomer))).Post("/", h.create)
	r.Get("/{refundId}", h.getByID)
	r.With(auth.RequireRole(string(user.RoleAdministrator))).Put("/{refundId}", h.decide)
	return r
}

// @Summary      List refund requests
// @Description  Customers get their own refund requests; the userId filter is ignored for them. Administrators get all of them, with the AI result in analysis. customer is null in lists. failed means that the refund was approved but the bank returned the money, so it has to be paid back another way; the game stays removed and the receipt stays valid. Sorted by creation time, oldest first, by default.
// @Tags         refunds
// @Produce      json
// @Security     BearerAuth
// @Param        userId   query     int     false  "Only requests of this user (administrators only)"  minimum(1)
// @Param        status   query     string  false  "Only requests with this status"                    Enums(pending, approved, rejected, failed)
// @Param        limit    query     int     false  "Number of requests to return"                      default(20)  minimum(1)  maximum(100)
// @Param        offset   query     int     false  "Number of requests to skip"                        default(0)   minimum(0)
// @Param        orderBy  query     string  false  "Field to order by"                                 default(createdAt)  Enums(id, status, createdAt, decidedAt)
// @Param        order    query     string  false  "Sort direction"                                    default(asc)        Enums(asc, desc)
// @Success      200      {object}  dto.RefundListResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      500      {object}  httpx.ErrorResponse
// @Router       /refunds [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var filter dto.RefundFilter
	if err := httpx.DecodeQuery(r, &filter); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	listing, err := h.service.List(r.Context(), actor, filter, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toListResponse(listing, opts, actor))
}

// @Summary      Request a refund
// @Description  Customers only, once per order item. A game that was never downloaded is refunded automatically within 14 days of the payment. Other requests are checked by AI: clear cases within the 14 days are refunded automatically, the rest stay pending for an administrator. The response contains the decision. An approved refund returns the money through Stripe, removes the game from the library and issues a refund receipt.
// @Tags         refunds
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateRefundRequest  true  "Refund request"
// @Success      201   {object}  dto.RefundResponse
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse  "Already requested, not paid, or the game was free"
// @Router       /refunds [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateRefundRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	d, err := h.service.Create(r.Context(), actor, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toDetailsResponse(d, actor))
}

// @Summary      Get a refund request
// @Description  Customers can only get their own requests. Administrators can get any request, with the AI result in analysis and the download count, payment date and refund history in customer; both are null for customers.
// @Tags         refunds
// @Produce      json
// @Security     BearerAuth
// @Param        refundId  path      int  true  "Refund request ID"
// @Success      200       {object}  dto.RefundResponse
// @Failure      400       {object}  httpx.ErrorResponse
// @Failure      401       {object}  httpx.ErrorResponse
// @Failure      403       {object}  httpx.ErrorResponse
// @Failure      404       {object}  httpx.ErrorResponse
// @Router       /refunds/{refundId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "refundId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	d, err := h.service.GetByID(r.Context(), actor, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toDetailsResponse(d, actor))
}

// @Summary      Decide a refund request
// @Description  Administrators only, for pending requests. approve returns the money through Stripe, removes the game from the library and issues a refund receipt; if Stripe fails, the request stays pending and can be approved again without paying twice.
// @Tags         refunds
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        refundId  path      int                      true  "Refund request ID"
// @Param        body      body      dto.DecideRefundRequest  true  "Decision"
// @Success      200       {object}  dto.RefundResponse
// @Failure      400       {object}  httpx.ErrorResponse
// @Failure      401       {object}  httpx.ErrorResponse
// @Failure      403       {object}  httpx.ErrorResponse
// @Failure      404       {object}  httpx.ErrorResponse
// @Failure      409       {object}  httpx.ErrorResponse  "Already decided, or Stripe refused the refund"
// @Failure      500       {object}  httpx.ErrorResponse
// @Router       /refunds/{refundId} [put]
func (h *Handler) decide(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "refundId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var req dto.DecideRefundRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	d, err := h.service.Decide(r.Context(), actor, id, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toDetailsResponse(d, actor))
}
