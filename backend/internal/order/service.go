package order

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unicode/utf8"

	"ogs/internal/game"
	"ogs/internal/order/dto"
	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/user"
)

const (
	minCheckoutAmount = 50
	freePaymentMethod = "free"

	maxBillingNameLength  = 200
	maxBillingEmailLength = 255
)

type Users interface {
	GetByID(ctx context.Context, id uint) (*user.User, error)
}

type Refunds interface {
	MarkFailed(ctx context.Context, requestID uint, stripeRefundID string) error
}

type Checkout struct {
	Order      *Order
	ReceiptIDs []uint
	URL        *string
}

type Service struct {
	repo     Repository
	users    Users
	payments Payments
	refunds  Refunds
	vatRate  int
}

func NewService(repo Repository, users Users, payments Payments, refunds Refunds, vatRate int) *Service {
	return &Service{repo: repo, users: users, payments: payments, refunds: refunds, vatRate: vatRate}
}

func (s *Service) List(ctx context.Context, actor auth.Identity, filter dto.OrderFilter, opts crud.ListOptions) (crud.Page[Order], map[uint][]uint, error) {
	f := Filter{UserID: filter.UserID, Status: Status(filter.Status)}
	if !isAdministrator(actor) {
		f.UserID = &actor.UserID
	}
	page, err := s.repo.ListFiltered(ctx, f, opts)
	if err != nil {
		return crud.Page[Order]{}, nil, err
	}
	ids := make([]uint, len(page.Items))
	for i := range page.Items {
		ids[i] = page.Items[i].ID
	}
	receipts, err := s.repo.ReceiptIDs(ctx, ids)
	if err != nil {
		return crud.Page[Order]{}, nil, err
	}
	return page, receipts, nil
}

func (s *Service) GetByID(ctx context.Context, actor auth.Identity, id uint) (*Order, []uint, error) {
	o, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if o.UserID != actor.UserID && !isAdministrator(actor) {
		return nil, nil, ErrNotOwnOrder
	}
	receipts, err := s.repo.ReceiptIDs(ctx, []uint{o.ID})
	if err != nil {
		return nil, nil, err
	}
	return o, receipts[o.ID], nil
}

func (s *Service) Checkout(ctx context.Context, actor auth.Identity, req dto.CreateOrderRequest) (*Checkout, error) {
	games, err := s.repo.FindGames(ctx, req.GameIDs)
	if err != nil {
		return nil, err
	}
	if len(games) != len(req.GameIDs) {
		return nil, ErrUnknownGame
	}
	byID := make(map[uint]game.Game, len(games))
	for _, g := range games {
		byID[g.ID] = g
	}
	currency := byID[req.GameIDs[0]].Currency
	for _, g := range games {
		if g.Currency != currency {
			return nil, ErrMixedCurrencies
		}
	}

	owned, err := s.repo.OwnedGameIDs(ctx, actor.UserID, req.GameIDs)
	if err != nil {
		return nil, err
	}
	if len(owned) > 0 {
		return nil, ErrAlreadyOwned
	}

	o := &Order{UserID: actor.UserID, Status: StatusPending, Currency: currency}
	for _, id := range req.GameIDs {
		g := byID[id]
		o.Items = append(o.Items, OrderItem{GameID: g.ID, Game: g, Price: g.Price})
		o.TotalAmount += g.Price
	}
	if o.TotalAmount > 0 && o.TotalAmount < minCheckoutAmount {
		return nil, ErrTooCheap
	}
	if o.TotalAmount > 0 && !s.payments.Configured() {
		return nil, ErrPaymentsOff
	}

	u, err := s.users.GetByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	if err := s.replacePendingCheckouts(ctx, actor.UserID, req.GameIDs); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, o); err != nil {
		return nil, err
	}
	if o.TotalAmount == 0 {
		return s.grantFree(ctx, o, u)
	}
	return s.startCheckout(ctx, o, u)
}

func (s *Service) HandleWebhook(ctx context.Context, payload []byte, signature string) error {
	event, err := s.payments.ParseEvent(payload, signature)
	if err != nil {
		return err
	}
	switch event.Type {
	case EventPaid:
		return s.markPaid(ctx, event.SessionID)
	case EventFailed:
		return s.markFailed(ctx, event.SessionID)
	case EventRefundFailed:
		return s.refunds.MarkFailed(ctx, event.RefundRequestID, event.RefundID)
	default:
		return nil
	}
}

func (s *Service) replacePendingCheckouts(ctx context.Context, userID uint, gameIDs []uint) error {
	pending, err := s.repo.PendingWithGames(ctx, userID, gameIDs)
	if err != nil {
		return err
	}
	for _, o := range pending {
		if o.StripeSessionID == nil {
			continue
		}
		if err := s.payments.ExpireCheckout(ctx, *o.StripeSessionID); err != nil {
			return err
		}
		if err := s.repo.Cancel(ctx, o.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) startCheckout(ctx context.Context, o *Order, u *user.User) (*Checkout, error) {
	var lines []CheckoutLine
	for _, item := range o.Items {
		if item.Price > 0 {
			lines = append(lines, CheckoutLine{Title: item.Game.Title, UnitAmount: item.Price})
		}
	}
	session, err := s.payments.CreateCheckout(ctx, CheckoutRequest{
		OrderID:       o.ID,
		CustomerEmail: u.Email,
		Currency:      o.Currency,
		Lines:         lines,
	})
	if err == nil {
		err = s.repo.SetSession(ctx, o.ID, session.ID)
	}
	if err != nil {
		if cancelErr := s.repo.Cancel(context.WithoutCancel(ctx), o.ID); cancelErr != nil {
			err = errors.Join(err, cancelErr)
		}
		return nil, err
	}
	return &Checkout{Order: o, URL: &session.URL}, nil
}

func (s *Service) grantFree(ctx context.Context, o *Order, u *user.User) (*Checkout, error) {
	paid, err := s.repo.Fulfil(ctx, o.ID, s.purchase(o, u, PaidSession{PaymentMethod: freePaymentMethod}))
	if err != nil {
		if cancelErr := s.repo.Cancel(context.WithoutCancel(ctx), o.ID); cancelErr != nil {
			err = errors.Join(err, cancelErr)
		}
		return nil, err
	}
	receipts, err := s.repo.ReceiptIDs(ctx, []uint{paid.ID})
	if err != nil {
		return nil, err
	}
	return &Checkout{Order: paid, ReceiptIDs: receipts[paid.ID]}, nil
}

func (s *Service) markPaid(ctx context.Context, sessionID string) error {
	o, err := s.repo.FindBySession(ctx, sessionID)
	if errors.Is(err, ErrNotFound) {
		slog.WarnContext(ctx, "stripe webhook for an unknown checkout session", "session", sessionID)
		return nil
	}
	if err != nil {
		return err
	}
	if o.Status == StatusPaid {
		return nil
	}
	if o.Status == StatusCancelled {
		slog.WarnContext(ctx, "payment received for a cancelled order, fulfilling it", "order", o.ID)
	}
	paid, err := s.payments.GetPaidSession(ctx, sessionID)
	if err != nil {
		return err
	}
	_, err = s.repo.Fulfil(ctx, o.ID, s.purchase(o, &o.User, paid))
	return err
}

func (s *Service) markFailed(ctx context.Context, sessionID string) error {
	o, err := s.repo.FindBySession(ctx, sessionID)
	if errors.Is(err, ErrNotFound) {
		slog.WarnContext(ctx, "stripe webhook for an unknown checkout session", "session", sessionID)
		return nil
	}
	if err != nil {
		return err
	}
	return s.repo.Cancel(ctx, o.ID)
}

func (s *Service) purchase(o *Order, u *user.User, paid PaidSession) Purchase {
	name := paid.BillingName
	if name == "" {
		name = strings.TrimSpace(u.FirstName + " " + u.LastName)
	}
	email := paid.BillingEmail
	if email == "" {
		email = u.Email
	}
	var intentID *string
	if paid.PaymentIntentID != "" {
		intentID = &paid.PaymentIntentID
	}
	subtotal, tax := SplitVAT(o.TotalAmount, s.vatRate)
	return Purchase{
		PaymentIntentID: intentID,
		BillingName:     truncate(name, maxBillingNameLength),
		BillingEmail:    truncate(email, maxBillingEmailLength),
		BillingCountry:  paid.BillingCountry,
		PaymentMethod:   paid.PaymentMethod,
		CardBrand:       paid.CardBrand,
		CardLast4:       paid.CardLast4,
		Subtotal:        subtotal,
		TaxRate:         s.vatRate,
		TaxAmount:       tax,
	}
}

func SplitVAT(total int64, rate int) (subtotal, tax int64) {
	divisor := int64(10000 + rate)
	subtotal = (total*10000*2 + divisor) / (2 * divisor)
	return subtotal, total - subtotal
}

func truncate(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	return string([]rune(s)[:maxRunes])
}

func isAdministrator(actor auth.Identity) bool {
	return actor.Role == string(user.RoleAdministrator)
}
