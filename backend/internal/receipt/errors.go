package receipt

import "ogs/internal/platform/apperr"

var (
	ErrNotFound         = apperr.NotFound("receipt not found")
	ErrNotOwnReceipt    = apperr.Forbidden("you can only access your own receipts")
	ErrInvalidDateRange = apperr.Validation(map[string]string{"to": "must be on or after from"})
)
