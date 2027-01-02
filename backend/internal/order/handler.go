package order

import (
	"errors"
	"io"
	"net/http"

	"ogs/internal/order/dto"
	"ogs/internal/platform/apperr"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/httpx"
	"ogs/internal/user"

	"github.com/go-chi/chi/v5"
)

const maxWebhookBytes = 1 << 20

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
	r.Get("/{orderId}", h.getByID)
	return r
}

func (h *Handler) WebhookRoutes(r chi.Router) {
	r.Post("/stripe/webhook", h.webhook)
}

// @Summary      List orders
// @Description  Customers get their own orders; the userId filter is ignored for them. Administrators get all orders. Sorted by creation time, oldest first, by default; use order=desc for the newest first.
// @Tags         orders
// @Produce      json
// @Security     BearerAuth
// @Param        userId   query     int     false  "Only orders of this user (administrators only)"  minimum(1)
// @Param        status   query     string  false  "Only orders with this status"                    Enums(pending, paid, cancelled)
// @Param        limit    query     int     false  "Number of orders to return"                      default(20)  minimum(1)  maximum(100)
// @Param        offset   query     int     false  "Number of orders to skip"                        default(0)   minimum(0)
// @Param        orderBy  query     string  false  "Field to order by"                               default(createdAt)  Enums(id, status, totalAmount, createdAt, paidAt)
// @Param        order    query     string  false  "Sort direction"                                  default(asc)        Enums(asc, desc)
// @Success      200      {object}  dto.OrderListResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      500      {object}  httpx.ErrorResponse
// @Router       /orders [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	opts, err := httpx.ParseListOptions(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	var filter dto.OrderFilter
	if err := httpx.DecodeQuery(r, &filter); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	page, receipts, err := h.service.List(r.Context(), actor, filter, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toListResponse(page, receipts, opts))
}

// @Summary      Get an order
// @Description  Customers can only get their own orders; administrators can get any order. Includes the ids of the order's receipts.
// @Tags         orders
// @Produce      json
// @Security     BearerAuth
// @Param        orderId  path      int  true  "Order ID"
// @Success      200      {object}  dto.OrderResponse
// @Failure      400      {object}  httpx.ErrorResponse
// @Failure      401      {object}  httpx.ErrorResponse
// @Failure      403      {object}  httpx.ErrorResponse
// @Failure      404      {object}  httpx.ErrorResponse
// @Router       /orders/{orderId} [get]
func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParamID(r, "orderId")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	o, receiptIDs, err := h.service.GetByID(r.Context(), actor, id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(o, receiptIDs))
}

// @Summary      Create an order
// @Description  Customers only. Creates a pending order with the current prices of the games and a Stripe Checkout Session; redirect the customer to checkoutUrl to pay. The order becomes paid when Stripe confirms the payment. All games must have the same currency, and games the customer already owns cannot be bought again. Starting a new checkout cancels the customer's pending orders that contain any of the same games and expires their Checkout Sessions, so only the newest one can be paid. A Checkout Session can be paid for 1 hour. The total must be at least 0.50, or 0: a free order is paid at once, gets its receipt and has no checkoutUrl.
// @Tags         orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateOrderRequest  true  "Games to buy"
// @Success      201   {object}  dto.CheckoutResponse
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse  "The customer already owns one of the games, or is paying for one of them right now"
// @Failure      503   {object}  httpx.ErrorResponse  "Stripe is not configured on this server; free orders still work"
// @Router       /orders [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateOrderRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	actor, _ := auth.FromContext(r.Context())
	c, err := h.service.Checkout(r.Context(), actor, req)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toCheckoutResponse(c))
}

// @Summary      Stripe webhook
// @Description  Called by Stripe only, never by clients. The Stripe-Signature header is verified against the raw body. A paid Checkout Session marks the order paid, adds the games to the customer's library and issues the purchase receipt; an expired or failed one cancels the order. A failed refund marks its refund request as failed. Repeated events are ignored. Errors other than a bad signature return 500, so Stripe retries the event.
// @Tags         stripe
// @Accept       json
// @Param        Stripe-Signature  header  string  true  "Signature computed by Stripe"
// @Success      200
// @Failure      400  {object}  httpx.ErrorResponse
// @Failure      500  {object}  httpx.ErrorResponse
// @Router       /stripe/webhook [post]
func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBytes))
	if err != nil {
		httpx.Error(w, r, webhookReadError(err))
		return
	}

	if err := h.service.HandleWebhook(r.Context(), payload, r.Header.Get("Stripe-Signature")); err != nil {
		httpx.Error(w, r, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func webhookReadError(err error) error {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return apperr.Invalid("request body must be at most 1024 KB", nil)
	}
	return apperr.Invalid("request body could not be read", nil)
}
