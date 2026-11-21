package user

import (
	"context"

	"ogs/internal/platform/crud"
)

type Filter struct {
	Email     string
	FirstName string
	LastName  string
	Role      Role
}

type Repository interface {
	crud.Repository[User]
	ListFiltered(ctx context.Context, filter Filter, opts crud.ListOptions) (crud.Page[User], error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	CountByRole(ctx context.Context, role Role) (int64, error)
}
