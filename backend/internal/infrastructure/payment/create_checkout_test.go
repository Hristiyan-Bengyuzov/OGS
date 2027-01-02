package payment

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"ogs/internal/order"

	"github.com/stripe/stripe-go/v87"
)

func TestCreateCheckoutChargesTheShopCurrency(t *testing.T) {
	var sent url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		sent = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"cs_test_1","object":"checkout.session","url":"https://checkout.stripe.com/c/pay/cs_test_1"}`))
	}))
	defer server.Close()

	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{URL: stripe.String(server.URL)})
	payments := &Stripe{client: stripe.NewClient("sk_test_1", stripe.WithBackends(backends))}
	session, err := payments.CreateCheckout(t.Context(), order.CheckoutRequest{
		OrderID:  7,
		Currency: "USD",
		Lines:    []order.CheckoutLine{{Title: "Portal 2", UnitAmount: 1999}},
	})
	if err != nil {
		t.Fatalf("CreateCheckout: %v", err)
	}
	if session.ID != "cs_test_1" {
		t.Errorf("session id = %q, want cs_test_1", session.ID)
	}
	for field, want := range map[string]string{
		"adaptive_pricing[enabled]":              "false",
		"line_items[0][price_data][currency]":    "usd",
		"line_items[0][price_data][unit_amount]": "1999",
	} {
		if got := sent.Get(field); got != want {
			t.Errorf("%s = %q, want %q", field, got, want)
		}
	}
}
