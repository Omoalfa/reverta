package payments

import (
	"context"
	"net/http"
)

// Sandbox stands in for a provider without keys or real money. Its checkout goes straight back to the portal, and every order is paid.
type Sandbox struct{}

func (Sandbox) Checkout(_ context.Context, order Order) (string, error) {
	return order.ReturnURL, nil
}

func (Sandbox) Check(_ context.Context, order Order) (Receipt, error) {
	return Receipt{Status: Paid, AmountKobo: order.AmountKobo}, nil
}

func (Sandbox) Webhook(http.Header, []byte) (Event, error) {
	return Event{}, ErrForged
}
