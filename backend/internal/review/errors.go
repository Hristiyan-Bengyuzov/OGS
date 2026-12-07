package review

import "ogs/internal/platform/apperr"

var (
	ErrNotFound        = apperr.NotFound("review not found")
	ErrNotOwner        = apperr.Forbidden("you can only review games you own")
	ErrNotAuthor       = apperr.Forbidden("you can only change your own reviews")
	ErrAlreadyReviewed = apperr.Conflict("you have already reviewed this game")
	ErrChanged         = apperr.Conflict("the review was changed at the same time. reload it and try again")
)
