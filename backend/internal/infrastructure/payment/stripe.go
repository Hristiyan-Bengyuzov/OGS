package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ogs/internal/order"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

const (
	unknownPaymentMethod = "unknown"
	checkoutTTL          = time.Hour
)

type Config struct {
	SecretKey     string
	WebhookSecret string
	SuccessURL    string
	CancelURL     string
}

var _ order.Payments = (*Stripe)(nil)

type Stripe struct {
	client *stripe.Client
	cfg    Config
}

func NewStripe(cfg Config) *Stripe {
	return &Stripe{client: stripe.NewClient(cfg.SecretKey), cfg: cfg}
}

func (s *Stripe) Configured() bool {
	return s.cfg.SecretKey != "" && s.cfg.WebhookSecret != ""
}

func (s *Stripe) CreateCheckout(ctx context.Context, req order.CheckoutRequest) (order.CheckoutSession, error) {
	orderID := strconv.FormatUint(uint64(req.OrderID), 10)
	currency := strings.ToLower(req.Currency)
	params := &stripe.CheckoutSessionCreateParams{
		Mode:                     stripe.String(string(stripe.CheckoutSessionModePayment)),
		ClientReferenceID:        stripe.String(orderID),
		CustomerEmail:            stripe.String(req.CustomerEmail),
		BillingAddressCollection: stripe.String(string(stripe.CheckoutSessionBillingAddressCollectionRequired)),
		SuccessURL:               stripe.String(s.cfg.SuccessURL),
		CancelURL:                stripe.String(s.cfg.CancelURL),
		ExpiresAt:                stripe.Int64(time.Now().Add(checkoutTTL).Unix()),
		AdaptivePricing:          &stripe.CheckoutSessionCreateAdaptivePricingParams{Enabled: stripe.Bool(false)},
	}
	params.AddMetadata("order_id", orderID)
	for _, line := range req.Lines {
		params.LineItems = append(params.LineItems, &stripe.CheckoutSessionCreateLineItemParams{
			Quantity: stripe.Int64(1),
			PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
				Currency:   stripe.String(currency),
				UnitAmount: stripe.Int64(line.UnitAmount),
				ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{
					Name: stripe.String(line.Title),
				},
			},
		})
	}

	session, err := s.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return order.CheckoutSession{}, fmt.Errorf("create stripe checkout session for order %s: %w", orderID, err)
	}
	return order.CheckoutSession{ID: session.ID, URL: session.URL}, nil
}

func (s *Stripe) ParseEvent(payload []byte, signature string) (order.PaymentEvent, error) {
	if !s.Configured() {
		return order.PaymentEvent{}, order.ErrInvalidWebhook
	}
	event, err := webhook.ConstructEventWithOptions(payload, signature, s.cfg.WebhookSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
	if err != nil {
		return order.PaymentEvent{}, order.ErrInvalidWebhook
	}

	var eventType order.EventType
	switch event.Type {
	case stripe.EventTypeCheckoutSessionCompleted, stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded:
		eventType = order.EventPaid
	case stripe.EventTypeCheckoutSessionExpired, stripe.EventTypeCheckoutSessionAsyncPaymentFailed:
		eventType = order.EventFailed
	default:
		return order.PaymentEvent{Type: order.EventIgnored}, nil
	}

	var session stripe.CheckoutSession
	if event.Data == nil {
		return order.PaymentEvent{}, fmt.Errorf("stripe event %s has no data", event.ID)
	}
	if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
		return order.PaymentEvent{}, fmt.Errorf("decode checkout session of stripe event %s: %w", event.ID, err)
	}
	if event.Type == stripe.EventTypeCheckoutSessionCompleted && session.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
		return order.PaymentEvent{Type: order.EventIgnored}, nil
	}
	return order.PaymentEvent{Type: eventType, SessionID: session.ID}, nil
}

func (s *Stripe) GetPaidSession(ctx context.Context, sessionID string) (order.PaidSession, error) {
	params := &stripe.CheckoutSessionRetrieveParams{}
	params.AddExpand("payment_intent.payment_method")
	session, err := s.client.V1CheckoutSessions.Retrieve(ctx, sessionID, params)
	if err != nil {
		return order.PaidSession{}, fmt.Errorf("retrieve stripe checkout session %s: %w", sessionID, err)
	}

	paid := order.PaidSession{PaymentMethod: unknownPaymentMethod}
	if d := session.CustomerDetails; d != nil {
		paid.BillingName = d.Name
		paid.BillingEmail = d.Email
		if d.Address != nil && d.Address.Country != "" {
			country := d.Address.Country
			paid.BillingCountry = &country
		}
	}
	if pi := session.PaymentIntent; pi != nil {
		paid.PaymentIntentID = pi.ID
		if pm := pi.PaymentMethod; pm != nil {
			paid.PaymentMethod = string(pm.Type)
			if pm.Card != nil {
				brand := string(pm.Card.Brand)
				last4 := pm.Card.Last4
				paid.CardBrand = &brand
				paid.CardLast4 = &last4
			}
		}
	}
	return paid, nil
}

func (s *Stripe) ExpireCheckout(ctx context.Context, sessionID string) error {
	_, err := s.client.V1CheckoutSessions.Expire(ctx, sessionID, nil)
	if err == nil {
		return nil
	}
	session, getErr := s.client.V1CheckoutSessions.Retrieve(ctx, sessionID, nil)
	if getErr != nil {
		return fmt.Errorf("expire stripe checkout session %s: %w", sessionID, errors.Join(err, getErr))
	}
	switch session.Status {
	case stripe.CheckoutSessionStatusExpired:
		return nil
	case stripe.CheckoutSessionStatusComplete:
		return order.ErrPaymentInProgress
	default:
		return fmt.Errorf("expire stripe checkout session %s: %w", sessionID, err)
	}
}
