package guide

import "ogs/internal/platform/apperr"

var (
	ErrNotFound        = apperr.NotFound("guide not found")
	ErrSectionNotFound = apperr.NotFound("section not found")
	ErrImageNotFound   = apperr.NotFound("image not found")
	ErrVoteNotFound    = apperr.NotFound("you have not voted on this guide")
	ErrNotOwner        = apperr.Forbidden("you can only write guides for games you own")
	ErrNotAuthor       = apperr.Forbidden("you can only change your own guides")
	ErrOwnGuide        = apperr.Forbidden("you cannot vote on your own guide")
)
