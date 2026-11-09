package genre

import "ogs/internal/platform/apperr"

var (
	ErrNotFound  = apperr.NotFound("genre not found")
	ErrNameTaken = apperr.Conflict("a genre with this name already exists")
	ErrInUse     = apperr.Conflict("genre is assigned to games. remove it from them first")
)
