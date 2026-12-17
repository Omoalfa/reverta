package feature_test

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"net/http"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"

	"app/payments"
	"app/tests"
)

var order = payments.Order{Reference: "rv-1", AmountKobo: 5_000_000_00, Email: "dev@reverta.test", ReturnURL: "https://portal.test/deals/1"}

func TestPaystackOpensACheckout(t *testing.T) {
	client := tests.New(t)
	api := httpclienttest.New(client).Respond("paystack.test/transaction/initialize", httpclienttest.JSON(map[string]any{
		"status": true, "data": map[string]any{"authorization_url": "https://checkout.paystack.com/abc"},
	}))

	url, err := payments.NewPaystack("https://paystack.test", "sk_test_1").Checkout(client.Context(), order)
	if err != nil || url != "https://checkout.paystack.com/abc" {
		t.Fatalf("checkout = %q, %v", url, err)
	}
	api.AssertSent(func(req *httpclienttest.Request) bool {
		sent := req.Data()
		return req.HasHeader("Authorization", "Bearer sk_test_1") &&
			sent["reference"] == "rv-1" && sent["amount"] == float64(5_000_000_00) && sent["callback_url"] == order.ReturnURL
	})
}

func TestPaystackSaysWhetherAnOrderIsPaid(t *testing.T) {
	for status, want := range map[string]payments.Receipt{
		"success":   {Status: payments.Paid, AmountKobo: 5_000_000_00},
		"abandoned": {Status: payments.Pending},
		"ongoing":   {Status: payments.Pending},
		"failed":    {Status: payments.Failed},
	} {
		client := tests.New(t)
		httpclienttest.New(client).Respond("paystack.test/transaction/verify/rv-1", httpclienttest.JSON(map[string]any{
			"status": true, "data": map[string]any{"status": status, "amount": 5_000_000_00, "currency": "NGN"},
		}))

		got, err := payments.NewPaystack("https://paystack.test", "sk_test_1").Check(client.Context(), order)
		if err != nil || got != want {
			t.Errorf("%s: got %+v, %v, want %+v", status, got, err, want)
		}
	}
}

func TestPaystackWebhooksMustBeSigned(t *testing.T) {
	signed := func(key, body string) http.Header {
		mac := hmac.New(sha512.New, []byte(key))
		mac.Write([]byte(body))
		return http.Header{"X-Paystack-Signature": {hex.EncodeToString(mac.Sum(nil))}}
	}
	paid := `{"event":"charge.success","data":{"reference":"rv-1"}}`
	other := `{"event":"transfer.success","data":{"reference":"rv-1"}}`
	paystack := payments.NewPaystack("https://paystack.test", "sk_test_1")

	for body, want := range map[string]payments.Event{
		paid: {Type: payments.PaymentSucceeded, Reference: "rv-1"},
		`{"event":"charge.failed","data":{"reference":"rv-1"}}`:                          {Type: payments.PaymentFailed, Reference: "rv-1"},
		`{"event":"charge.dispute.create","data":{"transaction":{"reference":"rv-1"}}}`:  {Type: payments.PaymentDisputed, Reference: "rv-1"},
		`{"event":"charge.dispute.resolve","data":{"transaction":{"reference":"rv-1"}}}`: {Type: payments.DisputeResolved, Reference: "rv-1"},
		other: {Type: payments.Ignored},
	} {
		if got, err := paystack.Webhook(signed("sk_test_1", body), []byte(body)); err != nil || got != want {
			t.Errorf("%s: got %+v, %v, want %+v", body, got, err, want)
		}
	}
	for name, header := range map[string]http.Header{"no signature": {}, "another key": signed("sk_test_2", paid), "another body": signed("sk_test_1", other)} {
		if _, err := paystack.Webhook(header, []byte(paid)); !errors.Is(err, payments.ErrForged) {
			t.Errorf("%s: got %v, want ErrForged", name, err)
		}
	}
}

func TestTheGatewayIsChosenInTheEnvironment(t *testing.T) {
	for name, test := range map[string]struct {
		env     map[string]string
		current string
		fails   bool
	}{
		"local without keys":     {map[string]string{"APP_ENV": "local"}, "sandbox", false},
		"local with paystack":    {map[string]string{"APP_ENV": "local", "PAYMENT_GATEWAY": "paystack", "PAYSTACK_SECRET_KEY": "sk"}, "paystack", false},
		"paystack without a key": {map[string]string{"APP_ENV": "local", "PAYMENT_GATEWAY": "paystack"}, "", true},
		"production sandbox":     {map[string]string{"APP_ENV": "production", "PAYMENT_GATEWAY": "sandbox"}, "", true},
		"production unset":       {map[string]string{"APP_ENV": "production"}, "", true},
	} {
		env := new(config.Env).With(test.env)
		gateways := payments.FromEnv(env)
		if failed := env.Err() != nil; failed != test.fails {
			t.Errorf("%s: error = %v", name, env.Err())
		}
		if !test.fails && gateways.Current != test.current {
			t.Errorf("%s: current = %q, want %q", name, gateways.Current, test.current)
		}
	}
}
