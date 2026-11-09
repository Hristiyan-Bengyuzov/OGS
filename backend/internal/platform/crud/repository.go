package crud

import "context"

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

type SortOrder string

const (
	Asc  SortOrder = "asc"
	Desc SortOrder = "desc"
)

type ListOptions struct {
	Limit   int
	Offset  int
	OrderBy string
	Order   SortOrder
}

type Page[T any] struct {
	Items []T
	Total int64
}

type Repository[T any] interface {
	List(ctx context.Context, opts ListOptions) (Page[T], error)
	GetByID(ctx context.Context, id uint) (*T, error)
	Create(ctx context.Context, entity *T) error
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id uint) error
}
