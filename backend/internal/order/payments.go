package order

import "context"

type EventType int

const (
	EventIgnored EventType = iota
	EventPaid
	EventFailed
	EventRefundFailed
)

type Payments interface {
	Configured() bool
	CreateCheckout(ctx context.Context, req CheckoutRequest) (CheckoutSession, error)
	ParseEvent(payload []byte, signature string) (PaymentEvent, error)
	GetPaidSession(ctx context.Context, sessionID string) (PaidSession, error)
	ExpireCheckout(ctx context.Context, sessionID string) error
}

type CheckoutRequest struct {
	OrderID       uint
	CustomerEmail string
	Currency      string
	Lines         []CheckoutLine
}

type CheckoutLine struct {
	Title      string
	UnitAmount int64
}

type CheckoutSession struct {
	ID  string
	URL string
}

type PaymentEvent struct {
	Type            EventType
	SessionID       string
	RefundID        string
	RefundRequestID uint
}

type PaidSession struct {
	PaymentIntentID string
	BillingName     string
	BillingEmail    string
	BillingCountry  *string
	PaymentMethod   string
	CardBrand       *string
	CardLast4       *string
}
