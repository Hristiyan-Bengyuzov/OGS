package library

import "ogs/internal/platform/apperr"

var (
	ErrNotFound = apperr.NotFound("this game is not in your library")
	ErrRevoked  = apperr.Forbidden("this game was refunded and can no longer be downloaded")
	ErrNoFile   = apperr.NotFound("this game has no file to download yet")
)
