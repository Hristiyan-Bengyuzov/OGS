package game

import "ogs/internal/platform/apperr"

var (
	ErrNotFound         = apperr.NotFound("game not found")
	ErrConcurrentUpload = apperr.Conflict("another upload for this game finished at the same time. try again")
	ErrNoDescription    = apperr.Conflict("the game has no description. add one to get genre suggestions")
)
