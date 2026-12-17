package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/payments"
	"app/tests"
)

func closeDispute(client *laraveltest.Client, admin *models.User, payment models.Payment, outcome string) {
	client.ActingAs(admin).Post(fmt.Sprintf("/admin/payments/%d/dispute-outcome", payment.ID),
		url.Values{"outcome": {outcome}, "note": {"Seen on the provider's dashboard."}}).AssertRedirect("/admin/escrow")
}

func assertBooks(t *testing.T, client *laraveltest.Client, want models.Books) {
	t.Helper()
	want.HeldKobo, want.Balanced = want.InEscrowKobo, true
	if books, err := models.TakeBooks(client.Context()); err != nil || books != want {
		t.Errorf("books = %+v (%v), want %+v", books, err, want)
	}
}

func TestTheAdminSeesWhereTheMoneyIs(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	provider, deal, payment, owner, _ := paidDeal(t, client)
	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()

	client.ActingAs(&admin).Get("/admin/escrow").
		AssertOK().
		AssertInertia("Admin/Escrow").
		AssertProp("books.in_escrow_kobo", 5_000_000_00).
		AssertProp("books.balanced", true).
		AssertProp("holds.0.deal_id", deal.ID).
		AssertProp("disputes.0.reference", payment.Reference).
		AssertProp("entries.total", 1)
	client.ActingAs(&admin).Get("/admin").AssertOK().AssertProp("stats.disputes", 1)
	client.ActingAs(owner).Get("/admin/escrow").AssertForbidden()
}

func TestMoneyWeKeptUnfreezesWithTheLostDaysBack(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	provider, deal, payment, owner, _ := paidDeal(t, client)
	start := time.Now()

	client.TravelTo(start.AddDate(0, 0, 2))
	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()
	client.TravelTo(start.AddDate(0, 0, 12))
	closeDispute(client, &admin, payment, "kept")

	hold, err := deal.UpfrontHold(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if hold.DisputedAt != nil || hold.HeldUntil.Sub(start).Round(time.Hour) != 24*24*time.Hour {
		t.Errorf("hold = %+v, want it unfrozen, with 24 days from the payment to sign", hold)
	}
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": owner.ID, "type": models.NotifyDisputeClosed})
	assertBooks(t, client, models.Books{InEscrowKobo: 5_000_000_00, ReceivedKobo: 5_000_000_00})

	// It closes once, and a late repeat of the old news doesn't freeze the money again.
	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/payments/%d/dispute-outcome", payment.ID), url.Values{"outcome": {"lost"}, "note": {"x"}}).AssertInvalid("outcome")
	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()
	client.AssertDatabaseHas("escrow_holds", map[string]any{"id": hold.ID, "disputed_at": nil})
}

func TestMoneyTheBankTookBackHasToBePaidAgain(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	provider, deal, payment, owner, developer := paidDeal(t, client)
	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()
	closeDispute(client, &admin, payment, "lost")

	assertBooks(t, client, models.Books{})
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": owner.ID, "type": models.NotifyPaymentReversed})
	client.ActingAs(owner).GetJSON(fmt.Sprintf("/api/v1/deals/%d", deal.ID)).AssertJSONPath("escrow.status", "awaiting_deposit")

	// Old news about the first payment doesn't bring its money back.
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()
	assertBooks(t, client, models.Books{})

	second := client.ActingAs(developer).PostJSON(fmt.Sprintf("/api/v1/deals/%d/payments", deal.ID), nil).AssertCreated().JSON[models.Payment]()
	provider.send(client, payments.PaymentSucceeded, second.Reference).AssertOK()
	assertBooks(t, client, models.Books{InEscrowKobo: 5_000_000_00, ReceivedKobo: 5_000_000_00})
}

func TestABankCanTakeBackMoneyAlreadyInTheWallet(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	provider, deal, payment, owner, developer := paidDeal(t, client)
	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID), map[string]any{"reason": "Sold."}).AssertOK()
	assertBooks(t, client, models.Books{InUsersKobo: 5_000_000_00, ReceivedKobo: 5_000_000_00})

	provider.send(client, payments.DisputeResolved, payment.Reference).AssertOK()
	closeDispute(client, &admin, payment, "lost")

	assertBooks(t, client, models.Books{})
	assertMoney(t, client, developer, 0, 0)
}

func TestOnlyAnOpenDisputeIsClosed(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	_, _, payment, _, _ := paidDeal(t, client)

	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/payments/%d/dispute-outcome", payment.ID), url.Values{"outcome": {"lost"}, "note": {"x"}}).AssertInvalid("outcome")
	if count, err := model.Query[models.WalletEntry]().Count(client.Context()); err != nil || count != 1 {
		t.Errorf("entries = %d (%v), want only the deposit", count, err)
	}
}
