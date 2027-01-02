package review

import (
	"context"
	"time"

	"ogs/internal/ai"
	"ogs/internal/platform/crud"
)

type Summary struct {
	AverageRating    *float64
	AverageSentiment *float64
}

type QueueFilter struct {
	Status         Status
	DecisionSource ai.DecisionSource
}

type Repository interface {
	ListVisible(ctx context.Context, gameID, viewerID uint, opts crud.ListOptions) (crud.Page[Review], error)
	Summarize(ctx context.Context, gameID, viewerID uint) (Summary, error)
	GetByID(ctx context.Context, id uint) (*Review, error)
	GetByAuthor(ctx context.Context, userID, gameID uint) (*Review, error)
	OwnsGame(ctx context.Context, userID, gameID uint) (bool, error)
	HasReviewed(ctx context.Context, userID, gameID uint) (bool, error)
	Create(ctx context.Context, rv *Review) error
	UpdateUnchanged(ctx context.Context, rv *Review, readAt time.Time) error
	Delete(ctx context.Context, id uint) error
	ListQueue(ctx context.Context, filter QueueFilter, opts crud.ListOptions) (crud.Page[Review], error)
	Moderate(ctx context.Context, id uint, status Status, administratorID uint) error
}
