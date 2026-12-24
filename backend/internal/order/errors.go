package order

import "ogs/internal/platform/apperr"

var (
	ErrNotFound          = apperr.NotFound("order not found")
	ErrNotOwnOrder       = apperr.Forbidden("you can only access your own orders")
	ErrAlreadyOwned      = apperr.Conflict("you already own one of these games")
	ErrUnknownGame       = apperr.Validation(map[string]string{"gameIds": "contains a game that does not exist"})
	ErrMixedCurrencies   = apperr.Validation(map[string]string{"gameIds": "must all be priced in the same currency"})
	ErrTooCheap          = apperr.Validation(map[string]string{"gameIds": "must be free or add up to at least 0.50"})
	ErrInvalidWebhook    = apperr.Invalid("invalid webhook signature", nil)
	ErrPaymentInProgress = apperr.Conflict("a payment for one of these games is already in progress")
	ErrPaymentsOff       = apperr.Unavailable("payments are not set up on this server yet")
)
