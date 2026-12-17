// Package payments takes money through a provider's checkout. The rest of the app knows only Gateway, so changing provider
// means writing another one and setting PAYMENT_GATEWAY.
package payments

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/config"
)

// Order is one payment we ask someone to make.
type Order struct {
	// Reference is ours and unique. The provider sends it back with everything it says about the payment.
	Reference  string
	AmountKobo int64
	Email      string
	// ReturnURL is where the provider sends the payer after the checkout.
	ReturnURL string
}

type Status string

const (
	Pending Status = "pending" // not paid yet, but it still can be
	Paid    Status = "paid"
	Failed  Status = "failed" // needs a new order to try again
)

// Receipt is the provider's own word on an order.
type Receipt struct {
	Status     Status
	AmountKobo int64
}

type Gateway interface {
	// Checkout opens a payment page for the order and returns its address.
	Checkout(ctx context.Context, order Order) (url string, err error)
	// Check asks the provider whether the order has been paid.
	Check(ctx context.Context, order Order) (Receipt, error)
	// Webhook checks that a message really is from the provider, and says what it's about.
	Webhook(header http.Header, body []byte) (Event, error)
}

type EventType string

const (
	PaymentSucceeded EventType = "payment_succeeded"
	PaymentFailed    EventType = "payment_failed"
	// PaymentDisputed is a payer asking their bank for the money back, after we were paid.
	PaymentDisputed EventType = "payment_disputed"
	DisputeResolved EventType = "dispute_resolved"
	// Ignored is news we have no use for.
	Ignored EventType = "ignored"
)

// Event is a provider's news about an order. It only tells us to look: Check has the facts before any money is recorded.
type Event struct {
	Type      EventType
	Reference string
}

// ErrForged is a webhook message the provider didn't sign.
var ErrForged = errors.New("the webhook message isn't signed by the provider")

// Gateways are the providers we have keys for. New payments go to Current. The others still finish what they started
// after a change of provider.
type Gateways struct {
	Current string
	ByName  map[string]Gateway
}

// FromEnv sets up the providers. The sandbox takes no real money, so it exists only on a developer's machine and in tests.
func FromEnv(env *config.Env) Gateways {
	gateways := Gateways{ByName: map[string]Gateway{}}
	if key := env.String("PAYSTACK_SECRET_KEY", ""); key != "" {
		gateways.ByName["paystack"] = NewPaystack(env.String("PAYSTACK_BASE_URL", "https://api.paystack.co"), key)
	}

	stage := env.String("APP_ENV", "production")
	if stage != "local" && stage != "testing" {
		env.Require("PAYMENT_GATEWAY")
	} else {
		gateways.ByName["sandbox"] = Sandbox{}
	}

	gateways.Current = env.Value("PAYMENT_GATEWAY", "sandbox", func(name string) (string, error) {
		if gateways.ByName[name] == nil {
			return "", errors.New("isn't a payment provider with its keys set here")
		}
		return name, nil
	})

	return gateways
}
