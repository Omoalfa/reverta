package payments

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"

	"go.laravel.com/httpclient"
)

type Paystack struct {
	key string
	api *httpclient.Client
}

func NewPaystack(baseURL, secretKey string) Paystack {
	return Paystack{
		key: secretKey,
		api: httpclient.BaseURL(baseURL).Token(secretKey).AcceptJSON().EnsureSuccessful(),
	}
}

func (p Paystack) Checkout(ctx context.Context, order Order) (string, error) {
	reply, err := p.api.JSON(map[string]any{
		"reference":    order.Reference,
		"amount":       order.AmountKobo,
		"currency":     "NGN",
		"email":        order.Email,
		"callback_url": order.ReturnURL,
	}).PostJSON[struct {
		Data struct {
			URL string `json:"authorization_url"`
		} `json:"data"`
	}](ctx, "/transaction/initialize")
	if err != nil {
		return "", err
	}
	if reply.Data.URL == "" {
		return "", fmt.Errorf("paystack opened no checkout for %s", order.Reference)
	}

	return reply.Data.URL, nil
}

func (p Paystack) Check(ctx context.Context, order Order) (Receipt, error) {
	reply, err := p.api.GetJSON[struct {
		Data struct {
			Status   string `json:"status"`
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		} `json:"data"`
	}](ctx, "/transaction/verify/"+url.PathEscape(order.Reference))
	if err != nil {
		return Receipt{}, err
	}

	switch reply.Data.Status {
	case "success":
		if reply.Data.Currency != "NGN" {
			return Receipt{}, fmt.Errorf("paystack took %s in %s, not naira", order.Reference, reply.Data.Currency)
		}
		return Receipt{Status: Paid, AmountKobo: reply.Data.Amount}, nil
	case "failed", "reversed":
		return Receipt{Status: Failed}, nil
	}

	// "abandoned" lands here too: Paystack says it of any checkout still waiting for its payer.
	return Receipt{Status: Pending}, nil
}

var paystackEvents = map[string]EventType{
	"charge.success":         PaymentSucceeded,
	"charge.failed":          PaymentFailed,
	"charge.dispute.create":  PaymentDisputed,
	"charge.dispute.resolve": DisputeResolved,
}

// Webhook messages carry an HMAC-SHA512 of the body, made with our secret key.
func (p Paystack) Webhook(header http.Header, body []byte) (Event, error) {
	signature, err := hex.DecodeString(header.Get("X-Paystack-Signature"))
	if err != nil {
		return Event{}, ErrForged
	}
	mac := hmac.New(sha512.New, []byte(p.key))
	mac.Write(body)
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return Event{}, ErrForged
	}

	var message struct {
		Event string `json:"event"`
		Data  struct {
			Reference   string `json:"reference"`
			Transaction struct {
				Reference string `json:"reference"`
			} `json:"transaction"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &message); err != nil {
		return Event{}, err
	}
	kind, known := paystackEvents[message.Event]
	if !known {
		return Event{Type: Ignored}, nil
	}

	// A dispute is a record of its own that names the payment it's about.
	reference := cmp.Or(message.Data.Reference, message.Data.Transaction.Reference)
	if reference == "" {
		return Event{}, fmt.Errorf("paystack sent %s without a reference", message.Event)
	}

	return Event{Type: kind, Reference: reference}, nil
}
