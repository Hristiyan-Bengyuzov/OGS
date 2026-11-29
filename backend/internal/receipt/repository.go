package receipt

import (
	"context"
	"time"

	"ogs/internal/platform/crud"
)

type Filter struct {
	UserID       *uint
	OrderID      *uint
	Kind         Kind
	IssuedFrom   *time.Time
	IssuedBefore *time.Time
}

type Repository interface {
	ListFiltered(ctx context.Context, filter Filter, opts crud.ListOptions) (crud.Page[Receipt], error)
	GetByID(ctx context.Context, id uint) (*Receipt, error)
}
