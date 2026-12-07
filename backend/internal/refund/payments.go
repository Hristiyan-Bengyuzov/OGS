package refund

import "context"

type Payments interface {
	Refund(ctx context.Context, p Payout) (refundID string, err error)
	FindRefund(ctx context.Context, p Payout) (refundID string, err error)
}

type Payout struct {
	RequestID       uint
	PaymentIntentID string
	Amount          int64
}
