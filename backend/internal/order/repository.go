package order

import (
	"context"

	"ogs/internal/game"
	"ogs/internal/platform/crud"
)

type Filter struct {
	UserID *uint
	Status Status
}

type Purchase struct {
	PaymentIntentID *string
	BillingName     string
	BillingEmail    string
	BillingCountry  *string
	PaymentMethod   string
	CardBrand       *string
	CardLast4       *string
	Subtotal        int64
	TaxRate         int
	TaxAmount       int64
}

type Repository interface {
	ListFiltered(ctx context.Context, filter Filter, opts crud.ListOptions) (crud.Page[Order], error)
	GetByID(ctx context.Context, id uint) (*Order, error)
	ReceiptIDs(ctx context.Context, orderIDs []uint) (map[uint][]uint, error)
	FindGames(ctx context.Context, ids []uint) ([]game.Game, error)
	OwnedGameIDs(ctx context.Context, userID uint, gameIDs []uint) ([]uint, error)
	Create(ctx context.Context, o *Order) error
	SetSession(ctx context.Context, orderID uint, sessionID string) error
	FindBySession(ctx context.Context, sessionID string) (*Order, error)
	PendingWithGames(ctx context.Context, userID uint, gameIDs []uint) ([]Order, error)
	Cancel(ctx context.Context, orderID uint) error
	Fulfil(ctx context.Context, orderID uint, p Purchase) (*Order, error)
}
