package game

import (
	"context"
	"time"

	"ogs/internal/genre"
	"ogs/internal/platform/crud"
)

type Filter struct {
	Search       string
	PublisherID  *uint
	GenreID      *uint
	MinPrice     *int64
	MaxPrice     *int64
	ReleasedFrom *time.Time
	ReleasedTo   *time.Time
}

type Repository interface {
	crud.Repository[Game]
	ListFiltered(ctx context.Context, filter Filter, opts crud.ListOptions) (crud.Page[Game], error)
	FindGenres(ctx context.Context, ids []uint) ([]genre.Genre, error)
	SaveCover(ctx context.Context, cover *Cover) (oldKey string, err error)
	SaveFile(ctx context.Context, file *File) (oldKey string, err error)
}
