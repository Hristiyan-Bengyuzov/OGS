package order

import (
	"context"
	"errors"
	"testing"

	"ogs/internal/game"
	"ogs/internal/order/dto"
	"ogs/internal/platform/auth"
	"ogs/internal/user"
)

var customer = auth.Identity{UserID: 7, Role: string(user.RoleCustomer)}

type fakeRepository struct {
	Repository
	games     []game.Game
	owned     []uint
	pending   []Order
	bySession *Order
	created   *Order
	session   string
	cancelled []uint
	fulfilled []Purchase
}

func (f *fakeRepository) FindGames(_ context.Context, ids []uint) ([]game.Game, error) {
	var found []game.Game
	for _, g := range f.games {
		for _, id := range ids {
			if g.ID == id {
				found = append(found, g)
			}
		}
	}
	return found, nil
}

func (f *fakeRepository) OwnedGameIDs(context.Context, uint, []uint) ([]uint, error) {
	return f.owned, nil
}

func (f *fakeRepository) PendingWithGames(context.Context, uint, []uint) ([]Order, error) {
	return f.pending, nil
}

func (f *fakeRepository) Create(_ context.Context, o *Order) error {
	o.ID = 100
	f.created = o
	return nil
}

func (f *fakeRepository) SetSession(_ context.Context, _ uint, sessionID string) error {
	f.session = sessionID
	return nil
}

func (f *fakeRepository) Cancel(_ context.Context, id uint) error {
	f.cancelled = append(f.cancelled, id)
	return nil
}

func (f *fakeRepository) FindBySession(context.Context, string) (*Order, error) {
	if f.bySession == nil {
		return nil, ErrNotFound
	}
	return f.bySession, nil
}

func (f *fakeRepository) Fulfil(_ context.Context, id uint, p Purchase) (*Order, error) {
	f.fulfilled = append(f.fulfilled, p)
	return &Order{ID: id, Status: StatusPaid}, nil
}

func (f *fakeRepository) ReceiptIDs(_ context.Context, ids []uint) (map[uint][]uint, error) {
	return map[uint][]uint{ids[0]: {1}}, nil
}

type fakeUsers struct{}

func (fakeUsers) GetByID(_ context.Context, id uint) (*user.User, error) {
	return &user.User{ID: id, Email: "ana@example.com", FirstName: "Ana", LastName: "Petrova"}, nil
}

type fakePayments struct {
	off     bool
	err     error
	event   PaymentEvent
	request CheckoutRequest
	expired []string
}

func (f *fakePayments) Configured() bool { return !f.off }

func (f *fakePayments) CreateCheckout(_ context.Context, req CheckoutRequest) (CheckoutSession, error) {
	f.request = req
	return CheckoutSession{ID: "cs_new", URL: "https://pay.example.com"}, f.err
}

func (f *fakePayments) ParseEvent([]byte, string) (PaymentEvent, error) { return f.event, f.err }

func (f *fakePayments) GetPaidSession(context.Context, string) (PaidSession, error) {
	return PaidSession{PaymentIntentID: "pi_1", PaymentMethod: "card"}, nil
}

func (f *fakePayments) ExpireCheckout(_ context.Context, id string) error {
	f.expired = append(f.expired, id)
	return nil
}

type fakeRefunds struct {
	err    error
	failed []PaymentEvent
}

func (f *fakeRefunds) MarkFailed(_ context.Context, requestID uint, stripeRefundID string) error {
	f.failed = append(f.failed, PaymentEvent{RefundID: stripeRefundID, RefundRequestID: requestID})
	return f.err
}

func catalog() []game.Game {
	return []game.Game{
		{ID: 1, Title: "Paid", Price: 1999, Currency: "USD"},
		{ID: 2, Title: "Free", Price: 0, Currency: "USD"},
		{ID: 3, Title: "Euro", Price: 999, Currency: "EUR"},
		{ID: 4, Title: "Cheap", Price: 49, Currency: "USD"},
	}
}

func TestSplitVAT(t *testing.T) {
	for _, tc := range []struct {
		total         int64
		rate          int
		subtotal, tax int64
	}{
		{1200, 2000, 1000, 200},
		{1999, 2000, 1666, 333},
		{1, 2000, 1, 0},
		{0, 2000, 0, 0},
		{1999, 0, 1999, 0},
	} {
		subtotal, tax := SplitVAT(tc.total, tc.rate)
		if subtotal != tc.subtotal || tax != tc.tax {
			t.Errorf("SplitVAT(%d, %d) = %d, %d, want %d, %d", tc.total, tc.rate, subtotal, tax, tc.subtotal, tc.tax)
		}
	}
	for total := range int64(5000) {
		if subtotal, tax := SplitVAT(total, 2000); subtotal+tax != total || tax < 0 {
			t.Fatalf("SplitVAT(%d) loses money: %d + %d", total, subtotal, tax)
		}
	}
}

func TestCheckoutRefuses(t *testing.T) {
	for name, tc := range map[string]struct {
		games    []uint
		owned    []uint
		payments fakePayments
		want     error
	}{
		"unknown game":     {games: []uint{1, 99}, want: ErrUnknownGame},
		"mixed currencies": {games: []uint{1, 3}, want: ErrMixedCurrencies},
		"owned game":       {games: []uint{1}, owned: []uint{1}, want: ErrAlreadyOwned},
		"below minimum":    {games: []uint{4}, want: ErrTooCheap},
		"payments off":     {games: []uint{1}, payments: fakePayments{off: true}, want: ErrPaymentsOff},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepository{games: catalog(), owned: tc.owned}
			service := NewService(repo, fakeUsers{}, &tc.payments, &fakeRefunds{}, 2000)
			_, err := service.Checkout(t.Context(), customer, dto.CreateOrderRequest{GameIDs: tc.games})
			if !errors.Is(err, tc.want) {
				t.Errorf("got error %v, want %v", err, tc.want)
			}
			if repo.created != nil {
				t.Error("an order was created")
			}
		})
	}
}

func TestCheckoutStartsAPayment(t *testing.T) {
	old := "cs_old"
	repo := &fakeRepository{games: catalog(), pending: []Order{{ID: 50, StripeSessionID: &old}}}
	payments := &fakePayments{}
	service := NewService(repo, fakeUsers{}, payments, &fakeRefunds{}, 2000)

	checkout, err := service.Checkout(t.Context(), customer, dto.CreateOrderRequest{GameIDs: []uint{1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	if checkout.URL == nil || repo.session != "cs_new" || repo.created.TotalAmount != 1999 {
		t.Errorf("got checkout %+v, session %q, total %d", checkout, repo.session, repo.created.TotalAmount)
	}
	if len(payments.request.Lines) != 1 {
		t.Errorf("free games should not be sent to the payment page, got %v", payments.request.Lines)
	}
	if len(payments.expired) != 1 || payments.expired[0] != old || len(repo.cancelled) != 1 || repo.cancelled[0] != 50 {
		t.Errorf("the older checkout is still payable: expired %v, cancelled %v", payments.expired, repo.cancelled)
	}
	if len(repo.fulfilled) != 0 {
		t.Error("the order was fulfilled before it was paid")
	}
}

func TestCheckoutCancelsTheOrderWhenPaymentFails(t *testing.T) {
	repo := &fakeRepository{games: catalog()}
	service := NewService(repo, fakeUsers{}, &fakePayments{err: errors.New("stripe is down")}, &fakeRefunds{}, 2000)
	if _, err := service.Checkout(t.Context(), customer, dto.CreateOrderRequest{GameIDs: []uint{1}}); err == nil {
		t.Fatal("the error was lost")
	}
	if len(repo.cancelled) != 1 || repo.cancelled[0] != 100 {
		t.Errorf("got cancelled orders %v", repo.cancelled)
	}
}

func TestFreeGamesNeedNoPayment(t *testing.T) {
	repo := &fakeRepository{games: catalog()}
	service := NewService(repo, fakeUsers{}, &fakePayments{off: true}, &fakeRefunds{}, 2000)
	checkout, err := service.Checkout(t.Context(), customer, dto.CreateOrderRequest{GameIDs: []uint{2}})
	if err != nil {
		t.Fatal(err)
	}
	if checkout.URL != nil || len(checkout.ReceiptIDs) != 1 || len(repo.fulfilled) != 1 {
		t.Errorf("got checkout %+v, fulfilled %v", checkout, repo.fulfilled)
	}
}

func TestWebhook(t *testing.T) {
	pending := func(status Status) *Order {
		return &Order{ID: 5, Status: status, TotalAmount: 1200, User: user.User{Email: "ana@example.com", FirstName: "Ana", LastName: "Petrova"}}
	}
	for name, tc := range map[string]struct {
		event                EventType
		order                *Order
		fulfilled, cancelled int
	}{
		"paid":                    {EventPaid, pending(StatusPending), 1, 0},
		"paid twice":              {EventPaid, pending(StatusPaid), 0, 0},
		"paid after cancellation": {EventPaid, pending(StatusCancelled), 1, 0},
		"failed":                  {EventFailed, pending(StatusPending), 0, 1},
		"unknown session":         {EventPaid, nil, 0, 0},
		"other event":             {EventIgnored, pending(StatusPending), 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepository{bySession: tc.order}
			service := NewService(repo, fakeUsers{}, &fakePayments{event: PaymentEvent{Type: tc.event, SessionID: "cs_1"}}, &fakeRefunds{}, 2000)
			if err := service.HandleWebhook(t.Context(), nil, ""); err != nil {
				t.Fatal(err)
			}
			if len(repo.fulfilled) != tc.fulfilled || len(repo.cancelled) != tc.cancelled {
				t.Fatalf("got %d fulfilled and %d cancelled", len(repo.fulfilled), len(repo.cancelled))
			}
			if tc.fulfilled == 1 {
				p := repo.fulfilled[0]
				if p.BillingName != "Ana Petrova" || p.Subtotal != 1000 || p.TaxAmount != 200 {
					t.Errorf("got purchase %+v", p)
				}
			}
		})
	}
}

func TestWebhookHandsOverFailedRefunds(t *testing.T) {
	for name, want := range map[string]error{"saved": nil, "not saved": errors.New("the database is down")} {
		t.Run(name, func(t *testing.T) {
			repo, refunds := &fakeRepository{}, &fakeRefunds{err: want}
			payments := &fakePayments{event: PaymentEvent{Type: EventRefundFailed, RefundID: "re_1", RefundRequestID: 20}}
			err := NewService(repo, fakeUsers{}, payments, refunds, 2000).HandleWebhook(t.Context(), nil, "")
			if !errors.Is(err, want) {
				t.Errorf("got error %v, want %v", err, want)
			}
			if len(refunds.failed) != 1 || refunds.failed[0].RefundID != "re_1" || refunds.failed[0].RefundRequestID != 20 {
				t.Errorf("got failed refunds %+v", refunds.failed)
			}
			if len(repo.fulfilled) != 0 || len(repo.cancelled) != 0 {
				t.Error("a failed refund changed an order")
			}
		})
	}
}

func TestWebhookRejectsABadSignature(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo, fakeUsers{}, &fakePayments{err: ErrInvalidWebhook, event: PaymentEvent{Type: EventPaid}}, &fakeRefunds{}, 2000)
	if err := service.HandleWebhook(t.Context(), nil, "forged"); !errors.Is(err, ErrInvalidWebhook) {
		t.Errorf("got error %v", err)
	}
	if len(repo.fulfilled) != 0 {
		t.Error("a forged event fulfilled an order")
	}
}
