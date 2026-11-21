package user

import "ogs/internal/platform/apperr"

var (
	ErrNotFound           = apperr.NotFound("user not found")
	ErrEmailTaken         = apperr.Conflict("a user with this e-mail already exists")
	ErrInvalidCredentials = apperr.Unauthorized("invalid e-mail or password")
	ErrNotOwnAccount      = apperr.Forbidden("you can only access your own account")
	ErrRoleChange         = apperr.Forbidden("only administrators can change roles")
	ErrLastAdministrator  = apperr.Conflict("the last administrator cannot be deleted or lose the administrator role")
)
