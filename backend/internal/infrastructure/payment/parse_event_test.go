package payment

import (
	"errors"
	"testing"

	"ogs/internal/order"

	"github.com/stripe/stripe-go/v87/webhook"
)

func TestParseEvent(t *testing.T) {
	const secret = "whsec_test"
	s := NewStripe(Config{SecretKey: "sk_test_fake", WebhookSecret: secret})
	event := func(name, object string) string {
		return `{"id":"evt_1","object":"event","type":"` + name + `","data":{"object":` + object + `}}`
	}
	for name, tc := range map[string]struct {
		payload string
		want    order.PaymentEvent
	}{
		"refund failed": {
			event("refund.failed", `{"id":"re_1","object":"refund","status":"failed","metadata":{"refund_request_id":"20"}}`),
			order.PaymentEvent{Type: order.EventRefundFailed, RefundID: "re_1", RefundRequestID: 20},
		},
		"refund made in the stripe dashboard": {
			event("refund.failed", `{"id":"re_2","object":"refund","status":"failed","metadata":{}}`),
			order.PaymentEvent{Type: order.EventRefundFailed, RefundID: "re_2"},
		},
		"refund updated": {event("refund.updated", `{"id":"re_1","object":"refund","status":"succeeded"}`), order.PaymentEvent{}},
		"checkout paid": {
			event("checkout.session.completed", `{"id":"cs_1","object":"checkout.session","payment_status":"paid"}`),
			order.PaymentEvent{Type: order.EventPaid, SessionID: "cs_1"},
		},
		"checkout completed, not paid yet": {
			event("checkout.session.completed", `{"id":"cs_1","object":"checkout.session","payment_status":"unpaid"}`),
			order.PaymentEvent{},
		},
		"checkout expired": {
			event("checkout.session.expired", `{"id":"cs_1","object":"checkout.session"}`),
			order.PaymentEvent{Type: order.EventFailed, SessionID: "cs_1"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: []byte(tc.payload), Secret: secret})
			got, err := s.ParseEvent(signed.Payload, signed.Header)
			if err != nil || got != tc.want {
				t.Errorf("got %+v and error %v, want %+v", got, err, tc.want)
			}
			if _, err := s.ParseEvent([]byte(tc.payload+" "), signed.Header); !errors.Is(err, order.ErrInvalidWebhook) {
				t.Errorf("a changed payload gave error %v", err)
			}
		})
	}
}
