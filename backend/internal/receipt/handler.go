package receipt

import (
	"net/http"

	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/receipt/dto"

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
	r.Get("/{receiptId}", h.getByID)
	return r
}

// @Summary      List receipts
// @Description  Customers get their own receipts; the userId filter is ignored for them. Administrators get all receipts. Every receipt includes its items. from and to are issue dates in UTC and both are inclusive; from must not be after to. Sorted by issue time, oldest first, by default; use order=desc for the newest first. Receipts are issued by OGS when an order is paid or a refund is approved and are never changed or deleted.
// @Tags         receipts
// @Produce      json
// @Security     BearerAuth
// @Param        userId   query     int     false  "Only receipts of this user (administrators only)"  minimum(1)
// @Param        orderId  query     int     false  "Only receipts of this order"                       minimum(1)
// @Param        kind     query     string  false  "Only receipts of this kind"                        Enums(purchase, refund)
// @Param        from     query     string  false  "Issued on or after this date (YYYY-MM-DD)"         format(date)
// @Param        to       query     string  false  "Issued on or before this date (YYYY-MM-DD)"        format(date)
// @Param        limit    query     int     false  "Number of receipts to return"                      default(20)  minimum(1)  maximum(100)
// @Param        offset   query     int     false  "Number of receipts to skip"                        default(0)   minimum(0)
// @Param        orderBy  query     string  false  "Field to order by"                                 default(issuedAt)  Enums(id, number, issuedAt, total)
// @Param        order    query     string  false  "Sort direction"                                    default(asc)       Enums(asc, desc)
// @Success      200      {object}  dto.ReceiptListResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      500      {object}  httpx.ErrorResponse
// @Router       /receipts [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var filter dto.ReceiptFilter
	if err := httpx.DecodeQuery(r, &filter); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	page, err := h.service.List(r.Context(), actor, filter, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toListResponse(page, opts))
}

// @Summary      Get a receipt
// @Description  Customers can only get their own receipts; administrators can get any receipt. Includes the receipt's items.
// @Tags         receipts
// @Produce      json
// @Security     BearerAuth
// @Param        receiptId  path      int  true  "Receipt ID"
// @Success      200        {object}  dto.ReceiptResponse
// @Failure      400        {object}  httpx.ErrorResponse
// @Failure      401        {object}  httpx.ErrorResponse
// @Failure      403        {object}  httpx.ErrorResponse
// @Failure      404        {object}  httpx.ErrorResponse
// @Router       /receipts/{receiptId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "receiptId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	rc, err := h.service.GetByID(r.Context(), actor, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(rc))
}
