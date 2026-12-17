package feature_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/payments"
	"app/tests"
)

const webhook = "/api/v1/webhooks/payments/test"

var paidInFull = payments.Receipt{Status: payments.Paid, AmountKobo: 5_000_000_00}

// checkout is a settled deal whose developer has the payment page open.
func checkout(t *testing.T, client *laraveltest.Client) (provider *gateway, deal models.Deal, payment models.Payment, owner, developer *models.User) {
	t.Helper()
	provider = useGateway(client)
	deal, owner, developer = settledDeal(t, client)
	payment = client.ActingAs(developer).PostJSON(fmt.Sprintf("/api/v1/deals/%d/payments", deal.ID), nil).AssertCreated().JSON[models.Payment]()

	return provider, deal, payment, owner, developer
}

func (g *gateway) send(client *laraveltest.Client, kind payments.EventType, reference string) *webtest.Response {
	g.event = payments.Event{Type: kind, Reference: reference}

	return client.WithHeader("X-Signed", "yes").PostJSON(webhook, map[string]any{})
}

func TestTheWebhookPutsThePaymentInEscrow(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ESCROW_DAYS": "10"}))
	provider, deal, payment, owner, developer := checkout(t, client)
	provider.receipt = paidInFull

	before := time.Now()
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()

	client.AssertDatabaseHas("payments", map[string]any{"id": payment.ID, "status": models.PaymentPaid})
	client.AssertDatabaseCount("escrow_entries", 1)
	client.AssertDatabaseHas("escrow_entries", map[string]any{"type": models.EscrowDeposit, "amount_kobo": 5_000_000_00})
	for _, side := range []*models.User{owner, developer} {
		client.AssertDatabaseHas("notifications", map[string]any{"user_id": side.ID, "type": models.NotifyUpfrontPaid})
	}

	view := client.ActingAs(owner).GetJSON(fmt.Sprintf("/api/v1/deals/%d", deal.ID)).AssertOK().AssertJSONPath("escrow.status", "held").
		JSON[struct {
		Escrow models.EscrowHold `json:"escrow"`
	}]()
	if until := view.Escrow.HeldUntil; until == nil || until.Sub(before).Round(time.Hour) != 10*24*time.Hour {
		t.Errorf("held_until = %v, want 10 days from now", until)
	}
}

func TestForgedWebhooksAreRefused(t *testing.T) {
	client := tests.New(t)
	provider, _, payment, _, _ := checkout(t, client)
	provider.receipt = paidInFull
	provider.event = payments.Event{Type: payments.PaymentSucceeded, Reference: payment.Reference}

	client.PostJSON(webhook, map[string]any{}).AssertStatus(http.StatusUnauthorized)
	client.PostJSON("/api/v1/webhooks/payments/nobody", map[string]any{}).AssertNotFound()
	client.AssertDatabaseHas("payments", map[string]any{"id": payment.ID, "status": models.PaymentPending})
}

func TestTheProviderHasTheLastWord(t *testing.T) {
	client := tests.New(t)
	provider, _, payment, _, _ := checkout(t, client)

	// The message says paid, but the provider itself doesn't.
	provider.receipt = payments.Receipt{Status: payments.Pending}
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()
	client.AssertDatabaseHas("escrow_holds", map[string]any{"status": models.EscrowAwaitingDeposit})

	// Less money than we asked for holds nothing.
	provider.receipt = payments.Receipt{Status: payments.Paid, AmountKobo: 100}
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertStatus(http.StatusInternalServerError)
	client.AssertDatabaseHas("escrow_holds", map[string]any{"status": models.EscrowAwaitingDeposit})

	provider.send(client, payments.PaymentSucceeded, "not-ours").AssertOK()
	provider.send(client, payments.Ignored, "").AssertOK()
}

func TestAFailedPaymentCanBeTriedAgain(t *testing.T) {
	client := tests.New(t)
	provider, deal, payment, _, developer := checkout(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/payments", deal.ID)

	provider.receipt = payments.Receipt{Status: payments.Failed}
	provider.send(client, payments.PaymentFailed, payment.Reference).AssertOK()
	client.AssertDatabaseHas("payments", map[string]any{"id": payment.ID, "status": models.PaymentFailed})

	second := client.ActingAs(developer).PostJSON(path, nil).AssertCreated().JSON[models.Payment]()
	if second.Reference == payment.Reference {
		t.Error("the second try reused the failed payment")
	}
}

func TestComingBackFromTheCheckoutConfirmsThePayment(t *testing.T) {
	client := tests.New(t)
	provider, deal, payment, owner, developer := checkout(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/payments", deal.ID)
	provider.receipt = paidInFull

	client.ActingAs(owner).PatchJSON(path, nil).AssertForbidden()
	client.ActingAs(developer).PatchJSON(path, nil).AssertOK().AssertJSONPath("status", "paid")
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()
	client.AssertDatabaseCount("escrow_entries", 1)
}

func TestGoingBackToPayFindsAPaymentWeMissed(t *testing.T) {
	client := tests.New(t)
	provider, deal, payment, _, developer := checkout(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)

	provider.receipt = payments.Receipt{Status: payments.Failed}
	second := client.ActingAs(developer).PostJSON(path+"/payments", nil).AssertCreated().JSON[models.Payment]()
	if second.Reference == payment.Reference {
		t.Error("a failed payment was opened again")
	}

	provider.receipt = paidInFull
	client.ActingAs(developer).PostJSON(path+"/payments", nil).AssertStatus(http.StatusConflict)
	client.ActingAs(developer).GetJSON(path).AssertJSONPath("escrow.status", "held").AssertJSONPath("escrow_days", float64(14))
}

func TestADisputeFreezesTheEscrow(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	provider, _, payment, _, _ := checkout(t, client)
	provider.receipt = paidInFull
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()

	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()
	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()
	client.AssertDatabaseMissing("escrow_holds", map[string]any{"disputed_at": nil})
	if told, err := model.Query[models.Notification]().WhereEq("user_id", admin.ID).Count(client.Context()); err != nil || told != 1 {
		t.Errorf("the admin was told %d times (%v), want once", told, err)
	}

	// Resolved doesn't mean we kept the money, so an admin looks first.
	provider.send(client, payments.DisputeResolved, payment.Reference).AssertOK()
	client.AssertDatabaseMissing("escrow_holds", map[string]any{"disputed_at": nil})
}
