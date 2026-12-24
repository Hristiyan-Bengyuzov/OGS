package refund

import (
	"errors"

	"ogs/internal/platform/apperr"
)

var (
	ErrNotFound         = apperr.NotFound("refund request not found")
	ErrNotOwnRefund     = apperr.Forbidden("you can only access your own refund requests")
	ErrUnknownItem      = apperr.Validation(map[string]string{"orderItemId": "is not an item of one of your orders"})
	ErrNotPaid          = apperr.Conflict("this order has not been paid")
	ErrFree             = apperr.Conflict("this game was free, there is nothing to refund")
	ErrAlreadyRequested = apperr.Conflict("a refund for this item has already been requested")
	ErrAlreadyDecided   = apperr.Conflict("this refund request has already been decided")
	ErrAlreadyRefunded  = apperr.Conflict("the money for this request has already been returned. approve it to finish the refund")
	ErrPaymentRefused   = apperr.Conflict("the payment provider refused the refund. check the payment there")
	ErrPaymentsOff      = apperr.Unavailable("payments are not set up on this server, so no refund can be sent")

	ErrDownloaded = errors.New("the game was downloaded while the refund was being approved")
)
