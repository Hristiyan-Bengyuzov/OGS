package publisher

import "ogs/internal/platform/apperr"

var (
	ErrNotFound  = apperr.NotFound("publisher not found")
	ErrNameTaken = apperr.Conflict("a publisher with this name already exists")
	ErrHasGames  = apperr.Conflict("publisher still has games. reassign or delete them first")
)
