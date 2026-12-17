package paymentwebhooks

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/payments"
	"app/services"
)

const maxBytes = 1 << 20

// Store takes a payment provider's news. Any answer but a 200 makes the provider send it again later.
func Store(r *web.Request) *web.Response {
	app := services.From(r)
	gateway := app.Payments.ByName[r.PathValue("gateway")]
	if gateway == nil {
		return web.Abort(http.StatusNotFound)
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxBytes))
	if err != nil {
		return web.Fail(err)
	}
	event, err := gateway.Webhook(r.Header, body)
	if errors.Is(err, payments.ErrForged) {
		return web.Abort(http.StatusUnauthorized)
	}
	if err != nil {
		return web.Fail(err)
	}

	switch event.Type {
	case payments.PaymentSucceeded, payments.PaymentFailed:
		err = actions.ConfirmPayment(r, app.Payments, app.EscrowDays, event.Reference)
	case payments.PaymentDisputed, payments.DisputeResolved:
		err = actions.FlagDispute(r, event.Reference, event.Type == payments.DisputeResolved)
	}
	if errors.Is(err, actions.ErrUnknownPayment) {
		// Sending it again wouldn't help.
		slog.WarnContext(r, "A webhook named a payment we don't have.", "reference", event.Reference)
		err = nil
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Text("ok")
}
