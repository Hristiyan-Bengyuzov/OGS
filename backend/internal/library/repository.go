package library

import (
	"context"

	"ogs/internal/platform/crud"
)

type Repository interface {
	ListOwned(ctx context.Context, userID uint, opts crud.ListOptions) (crud.Page[LibraryEntry], error)
	FindByGame(ctx context.Context, userID, gameID uint) (*LibraryEntry, error)
	CountDownload(ctx context.Context, entryID uint) error
}
