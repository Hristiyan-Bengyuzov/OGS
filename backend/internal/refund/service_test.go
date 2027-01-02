package refund

import (
	"context"
	"errors"
	"testing"
	"time"

	"ogs/internal/ai"
	"ogs/internal/order"
	"ogs/internal/platform/auth"
	"ogs/internal/refund/dto"
	"ogs/internal/user"
)

var (
	customer      = auth.Identity{UserID: 7, Role: string(user.RoleCustomer)}
	administrator = auth.Identity{UserID: 1, Role: string(user.RoleAdministrator)}
)

type fakeRepository struct {
	Repository
	order     order.Order
	price     int64
	requested bool
	downloads int
	history   History
	request   *RefundRequest
	approvals []Approval
	rejected  bool
}

func (f *fakeRepository) item() order.OrderItem {
	return order.OrderItem{ID: 3, OrderID: f.order.ID, GameID: 9, Price: f.price}
}

func (f *fakeRepository) FindItem(context.Context, uint, uint) (*order.OrderItem, error) {
	item := f.item()
	return &item, nil
}

func (f *fakeRepository) Orders(context.Context, []uint) (map[uint]order.Order, error) {
	return map[uint]order.Order{f.order.ID: f.order}, nil
}

func (f *fakeRepository) IsRequested(context.Context, uint) (bool, error) { return f.requested, nil }

func (f *fakeRepository) DownloadCount(context.Context, uint, uint) (int, error) {
	return f.downloads, nil
}

func (f *fakeRepository) History(context.Context, uint) (History, error) { return f.history, nil }

func (f *fakeRepository) Create(_ context.Context, rr *RefundRequest) error {
	rr.ID, rr.OrderItem = 20, f.item()
	f.request = rr
	return nil
}

func (f *fakeRepository) GetByID(context.Context, uint) (*RefundRequest, error) {
	return f.request, nil
}

func (f *fakeRepository) Approve(ctx context.Context, _ uint, a Approval, pay func(context.Context) (string, error)) error {
	if _, err := pay(ctx); err != nil {
		return err
	}
	f.approvals = append(f.approvals, a)
	f.request.Status = StatusApproved
	return nil
}

func (f *fakeRepository) Reject(context.Context, uint, uint) error {
	f.rejected = true
	f.request.Status = StatusRejected
	return nil
}

func (f *fakeRepository) MarkFailed(_ context.Context, id uint, stripeRefundID string) (bool, error) {
	if f.request == nil || f.request.ID != id || f.request.StripeRefundID == nil || *f.request.StripeRefundID != stripeRefundID {
		return false, ErrNotFound
	}
	if f.request.Status != StatusApproved {
		return false, nil
	}
	f.request.Status = StatusFailed
	return true, nil
}

type fakePayments struct {
	err     error
	found   string
	payouts []Payout
}

func (f *fakePayments) Refund(_ context.Context, p Payout) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.payouts = append(f.payouts, p)
	return "re_1", nil
}

func (f *fakePayments) FindRefund(context.Context, Payout) (string, error) { return f.found, nil }

type fakeJudge struct {
	answers ai.Answers
	err     error
	asked   bool
}

func (f *fakeJudge) Ask(context.Context, any, ai.Questions) (ai.Answers, error) {
	f.asked = true
	return f.answers, f.err
}

type fakeEvents struct{ names []string }

func (f *fakeEvents) Publish(_ context.Context, name string, _ any) { f.names = append(f.names, name) }

func answer(reason Reason, probability, abuse float64) *fakeJudge {
	return &fakeJudge{answers: ai.Answers{
		Choices: map[string]ai.ChoiceAnswer{reasonQuestion: {Choice: string(reason), Probabilities: map[string]float64{string(reason): probability}}},
		Nouls:   map[string]float64{abuseQuestion: abuse},
	}}
}

func paidOrder(age time.Duration) order.Order {
	paidAt, intent := time.Now().Add(-age), "pi_1"
	return order.Order{ID: 5, UserID: customer.UserID, Status: order.StatusPaid, PaidAt: &paidAt, StripePaymentIntentID: &intent}
}

var request = dto.CreateRefundRequest{OrderItemID: 3, Reason: string(ReasonTechnicalProblem), Description: "It crashes."}

func TestCreateDecides(t *testing.T) {
	const day = 24 * time.Hour
	honest := func() *fakeJudge { return answer(ReasonTechnicalProblem, 0.9, 0.1) }
	for name, tc := range map[string]struct {
		age       time.Duration
		downloads int
		approved  int64
		judge     *fakeJudge
		source    ai.DecisionSource
		asked     bool
	}{
		"never downloaded":          {day, 0, 0, honest(), ai.SourcePolicy, false},
		"downloaded, honest reason": {day, 1, 0, honest(), ai.SourceAI, true},
		"too late":                  {15 * day, 0, 0, honest(), "", true},
		"too many earlier refunds":  {day, 1, autoMaxEarlierRefunds, honest(), "", true},
		"likely abuse":              {day, 1, 0, answer(ReasonTechnicalProblem, 0.9, 0.21), "", true},
		"unclear reason":            {day, 1, 0, answer(ReasonTechnicalProblem, 0.79, 0.1), "", true},
		"other reason":              {day, 1, 0, answer(ReasonOther, 0.99, 0), "", true},
		"judge unavailable":         {day, 1, 0, &fakeJudge{err: ai.ErrUnavailable}, "", true},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepository{order: paidOrder(tc.age), price: 1999, downloads: tc.downloads, history: History{Approved: tc.approved}}
			payments, events := &fakePayments{}, &fakeEvents{}
			d, err := NewService(repo, payments, tc.judge, events).Create(t.Context(), customer, request)
			if err != nil {
				t.Fatal(err)
			}
			if tc.judge.asked != tc.asked {
				t.Errorf("judge asked: %v, want %v", tc.judge.asked, tc.asked)
			}
			if len(events.names) != 1 || events.names[0] != EventRequested {
				t.Errorf("got events %v", events.names)
			}
			if tc.source == "" {
				if d.Request.Status != StatusPending || len(payments.payouts) != 0 {
					t.Errorf("got status %q and payouts %v, want an administrator to decide", d.Request.Status, payments.payouts)
				}
				return
			}
			if len(repo.approvals) != 1 || repo.approvals[0].Source != tc.source {
				t.Fatalf("got approvals %+v, want one from %q", repo.approvals, tc.source)
			}
			if len(payments.payouts) != 1 || payments.payouts[0].Amount != 1999 {
				t.Errorf("got payouts %+v", payments.payouts)
			}
		})
	}
}

func TestCreateRefuses(t *testing.T) {
	unpaid := paidOrder(0)
	unpaid.Status = order.StatusPending
	for name, tc := range map[string]struct {
		repo fakeRepository
		want error
	}{
		"unpaid order":      {fakeRepository{order: unpaid, price: 1999}, ErrNotPaid},
		"free game":         {fakeRepository{order: paidOrder(0)}, ErrFree},
		"already requested": {fakeRepository{order: paidOrder(0), price: 1999, requested: true}, ErrAlreadyRequested},
	} {
		t.Run(name, func(t *testing.T) {
			payments := &fakePayments{}
			_, err := NewService(&tc.repo, payments, &fakeJudge{}, &fakeEvents{}).Create(t.Context(), customer, request)
			if !errors.Is(err, tc.want) || len(payments.payouts) != 0 {
				t.Errorf("got error %v and payouts %v, want %v", err, payments.payouts, tc.want)
			}
		})
	}
}

func TestFailedAutomaticRefundWaitsForAnAdministrator(t *testing.T) {
	repo := &fakeRepository{order: paidOrder(0), price: 1999}
	d, err := NewService(repo, &fakePayments{err: ErrPaymentRefused}, &fakeJudge{}, &fakeEvents{}).Create(t.Context(), customer, request)
	if err != nil {
		t.Fatal(err)
	}
	if d.Request.Status != StatusPending {
		t.Errorf("got status %q", d.Request.Status)
	}
}

func TestDecide(t *testing.T) {
	for name, tc := range map[string]struct {
		status   Status
		decision string
		found    string
		want     error
		payouts  int
		rejected bool
	}{
		"approve":                 {StatusPending, "approve", "", nil, 1, false},
		"reject":                  {StatusPending, "reject", "", nil, 0, true},
		"reject after a payout":   {StatusPending, "reject", "re_1", ErrAlreadyRefunded, 0, false},
		"decided earlier":         {StatusApproved, "approve", "", ErrAlreadyDecided, 0, false},
		"rejected, then approved": {StatusRejected, "approve", "", ErrAlreadyDecided, 0, false},
		"failed, then approved":   {StatusFailed, "approve", "", ErrAlreadyDecided, 0, false},
		"failed, then rejected":   {StatusFailed, "reject", "", ErrAlreadyDecided, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepository{order: paidOrder(0), price: 1999}
			repo.request = &RefundRequest{ID: 20, UserID: customer.UserID, Status: tc.status, OrderItem: repo.item()}
			payments := &fakePayments{found: tc.found}
			_, err := NewService(repo, payments, &fakeJudge{}, &fakeEvents{}).Decide(t.Context(), administrator, 20, dto.DecideRefundRequest{Decision: tc.decision})
			if !errors.Is(err, tc.want) {
				t.Fatalf("got error %v, want %v", err, tc.want)
			}
			if len(payments.payouts) != tc.payouts || repo.rejected != tc.rejected {
				t.Errorf("got %d payouts, rejected %v", len(payments.payouts), repo.rejected)
			}
		})
	}
}

func TestMarkFailed(t *testing.T) {
	refundID := "re_1"
	for name, tc := range map[string]struct {
		status   Status
		stored   *string
		refundID string
		want     Status
		events   int
	}{
		"approved":       {StatusApproved, &refundID, "re_1", StatusFailed, 1},
		"unknown refund": {StatusApproved, &refundID, "re_other", StatusApproved, 0},
		"not approved":   {StatusPending, nil, "re_1", StatusPending, 0},
		"failed earlier": {StatusFailed, &refundID, "re_1", StatusFailed, 0},
	} {
		t.Run(name, func(t *testing.T) {
			repo, events := &fakeRepository{order: paidOrder(0), price: 1999}, &fakeEvents{}
			source, administratorID := ai.SourceAdmin, administrator.UserID
			repo.request = &RefundRequest{ID: 20, UserID: customer.UserID, Status: tc.status, StripeRefundID: tc.stored,
				OrderItem: repo.item(), DecisionSource: &source, DecidedByID: &administratorID}
			service := NewService(repo, &fakePayments{}, &fakeJudge{}, events)
			for range 2 {
				if err := service.MarkFailed(t.Context(), 20, tc.refundID); err != nil {
					t.Fatal(err)
				}
			}
			if repo.request.Status != tc.want || *repo.request.DecisionSource != source || *repo.request.DecidedByID != administratorID {
				t.Errorf("got request %+v, want status %q and the same decision", repo.request, tc.want)
			}
			if len(events.names) != tc.events || tc.events == 1 && events.names[0] != EventFailed {
				t.Errorf("got events %v, want %d", events.names, tc.events)
			}
		})
	}
}
