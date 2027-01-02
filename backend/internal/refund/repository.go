package refund

import (
	"context"

	"ogs/internal/ai"
	"ogs/internal/order"
	"ogs/internal/platform/crud"
)

type Filter struct {
	UserID *uint
	Status Status
}

type History struct {
	Pending  int64
	Approved int64
	Rejected int64
	Failed   int64
}

type Approval struct {
	Source          ai.DecisionSource
	AdministratorID *uint
	NeverDownloaded bool
}

type Repository interface {
	ListFiltered(ctx context.Context, filter Filter, opts crud.ListOptions) (crud.Page[RefundRequest], error)
	GetByID(ctx context.Context, id uint) (*RefundRequest, error)
	Orders(ctx context.Context, ids []uint) (map[uint]order.Order, error)
	FindItem(ctx context.Context, userID, orderItemID uint) (*order.OrderItem, error)
	IsRequested(ctx context.Context, orderItemID uint) (bool, error)
	DownloadCount(ctx context.Context, userID, gameID uint) (int, error)
	History(ctx context.Context, userID uint) (History, error)
	Create(ctx context.Context, rr *RefundRequest) error
	Approve(ctx context.Context, id uint, a Approval, pay func(ctx context.Context) (refundID string, err error)) error
	Reject(ctx context.Context, id, administratorID uint) error
	MarkFailed(ctx context.Context, id uint, stripeRefundID string) (changed bool, err error)
}
