package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"ogs/internal/order"
	"ogs/internal/refund"

	"github.com/stripe/stripe-go/v87"
)

const refundRequestKey = "refund_request_id"

var _ refund.Payments = (*Stripe)(nil)

func (s *Stripe) Refund(ctx context.Context, p refund.Payout) (string, error) {
	existing, failed, err := s.findRefund(ctx, p)
	if err != nil {
		return "", err
	}
	if existing != "" {
		return existing, nil
	}

	params := &stripe.RefundCreateParams{
		PaymentIntent: stripe.String(p.PaymentIntentID),
		Amount:        stripe.Int64(p.Amount),
		Reason:        stripe.String(string(stripe.RefundReasonRequestedByCustomer)),
	}
	params.AddMetadata(refundRequestKey, requestID(p))
	params.SetIdempotencyKey(fmt.Sprintf("refund-%s-%d-%d", p.PaymentIntentID, p.RequestID, failed))
	created, err := s.client.V1Refunds.Create(ctx, params)
	var stripeErr *stripe.Error
	if errors.As(err, &stripeErr) && (stripeErr.Type == stripe.ErrorTypeInvalidRequest || stripeErr.Type == stripe.ErrorTypeCard) {
		slog.ErrorContext(ctx, "stripe refused a refund", "request", p.RequestID, "paymentIntent", p.PaymentIntentID, "error", err)
		return "", refund.ErrPaymentRefused
	}
	if err != nil {
		return "", fmt.Errorf("create stripe refund for request %d: %w", p.RequestID, err)
	}
	if isFailed(created) {
		slog.ErrorContext(ctx, "stripe refund failed", "request", p.RequestID, "refund", created.ID, "status", created.Status, "reason", created.FailureReason)
		return "", refund.ErrPaymentRefused
	}
	return created.ID, nil
}

func (s *Stripe) FindRefund(ctx context.Context, p refund.Payout) (string, error) {
	id, _, err := s.findRefund(ctx, p)
	return id, err
}

func (s *Stripe) findRefund(ctx context.Context, p refund.Payout) (id string, failed int, err error) {
	if !s.Configured() {
		return "", 0, refund.ErrPaymentsOff
	}
	params := &stripe.RefundListParams{PaymentIntent: stripe.String(p.PaymentIntentID)}
	params.Limit = stripe.Int64(100)
	for rf, err := range s.client.V1Refunds.List(ctx, params).All(ctx) {
		if err != nil {
			return "", 0, fmt.Errorf("list stripe refunds of %s: %w", p.PaymentIntentID, err)
		}
		if rf.Metadata[refundRequestKey] != requestID(p) {
			continue
		}
		if !isFailed(rf) {
			return rf.ID, failed, nil
		}
		failed++
	}
	return "", failed, nil
}

func refundFailed(event stripe.Event) (order.PaymentEvent, error) {
	if event.Data == nil {
		return order.PaymentEvent{}, fmt.Errorf("stripe event %s has no data", event.ID)
	}
	var rf stripe.Refund
	if err := json.Unmarshal(event.Data.Raw, &rf); err != nil {
		return order.PaymentEvent{}, fmt.Errorf("decode refund of stripe event %s: %w", event.ID, err)
	}
	id, err := strconv.ParseUint(rf.Metadata[refundRequestKey], 10, 0)
	if err != nil {
		id = 0
	}
	return order.PaymentEvent{Type: order.EventRefundFailed, RefundID: rf.ID, RefundRequestID: uint(id)}, nil
}

func isFailed(rf *stripe.Refund) bool {
	return rf.Status == stripe.RefundStatusFailed || rf.Status == stripe.RefundStatusCanceled
}

func requestID(p refund.Payout) string {
	return strconv.FormatUint(uint64(p.RequestID), 10)
}
