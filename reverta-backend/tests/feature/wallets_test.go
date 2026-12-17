package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/payments"
	"app/tests"
)

// paidDeal is one whose upfront payment is in escrow.
func paidDeal(t *testing.T, client *laraveltest.Client) (provider *gateway, deal models.Deal, payment models.Payment, owner, developer *models.User) {
	t.Helper()
	provider, deal, payment, owner, developer = checkout(t, client)
	provider.receipt = paidInFull
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()

	return provider, deal, payment, owner, developer
}

// assertMoney checks both wallets, and that together they hold every naira received.
func assertMoney(t *testing.T, client *laraveltest.Client, developer *models.User, inEscrow, inWallet int64) {
	t.Helper()
	ctx := client.Context()
	escrow, err := models.RevertaWallet(ctx, models.EscrowWallet)
	if err != nil {
		t.Fatal(err)
	}
	if balance, err := escrow.BalanceKobo(ctx); err != nil || balance != inEscrow {
		t.Errorf("escrow holds %d (%v), want %d", balance, err, inEscrow)
	}
	client.ActingAs(developer).GetJSON("/api/v1/wallet").AssertOK().AssertJSONPath("balance_kobo", float64(inWallet))

	received, err := model.Query[models.Payment]().WhereEq("status", models.PaymentPaid).Sum[int64](ctx, "amount_kobo")
	if err != nil || received != inEscrow+inWallet {
		t.Errorf("received %d (%v), but the wallets hold %d", received, err, inEscrow+inWallet)
	}
}

func TestTheOwnerEndingTalksRefundsTheDeveloper(t *testing.T) {
	client := tests.New(t)
	_, deal, _, owner, developer := paidDeal(t, client)
	assertMoney(t, client, developer, 5_000_000_00, 0)

	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID), map[string]any{"reason": "I'm selling instead."}).AssertOK()

	assertMoney(t, client, developer, 0, 5_000_000_00)
	client.AssertDatabaseHas("escrow_holds", map[string]any{"subject_id": deal.ID, "status": models.EscrowRefunded})
	client.AssertDatabaseHas("escrow_entries", map[string]any{"type": models.EscrowRefund, "created_by": owner.ID})
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": developer.ID, "type": models.NotifyWalletCredited, "link": "/wallet"})
	client.ActingAs(owner).GetJSON("/api/v1/wallet").AssertJSONPath("balance_kobo", float64(0))
	client.ActingAs(developer).GetJSON("/api/v1/wallet").
		AssertJSONPath("entries.total", float64(1)).
		AssertJSONPath("entries.data.0.type", "refund").
		AssertJSONPath("entries.data.0.deal_id", float64(deal.ID))
}

func TestTheDeveloperWaitsForTheDeadlineToTakeTheMoneyBack(t *testing.T) {
	client := tests.New(t)
	_, deal, _, _, developer := paidDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID)
	because := map[string]any{"reason": "The owner hasn't signed."}
	paidOn := time.Now()

	client.TravelTo(paidOn.AddDate(0, 0, 13))
	client.ActingAs(developer).PostJSON(path, because).AssertStatus(409)
	assertMoney(t, client, developer, 5_000_000_00, 0)

	client.TravelTo(paidOn.AddDate(0, 0, 15))
	client.ActingAs(developer).PostJSON(path, because).AssertOK()
	assertMoney(t, client, developer, 0, 5_000_000_00)
}

func TestDisputedMoneyStaysPut(t *testing.T) {
	client := tests.New(t)
	provider, deal, payment, owner, developer := paidDeal(t, client)
	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()

	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID), map[string]any{"reason": "Enough."}).AssertStatus(409)
	client.AssertDatabaseHas("deals", map[string]any{"id": deal.ID, "status": models.DealAgreement})
	assertMoney(t, client, developer, 5_000_000_00, 0)
}

func TestAPaymentAfterTheTalksEndedGoesToTheWallet(t *testing.T) {
	client := tests.New(t)
	provider, deal, payment, _, developer := checkout(t, client)
	client.ActingAs(developer).PostJSON(fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID), map[string]any{"reason": "Too slow."}).AssertOK()

	provider.receipt = paidInFull
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()

	assertMoney(t, client, developer, 0, 5_000_000_00)
	client.AssertDatabaseHas("escrow_holds", map[string]any{"subject_id": deal.ID, "status": models.EscrowAwaitingDeposit})
	client.ActingAs(developer).GetJSON("/api/v1/wallet").
		AssertJSONPath("entries.data.0.type", "unused_payment").
		AssertJSONPath("entries.data.0.deal_id", float64(deal.ID))
}

func TestWalletEntriesCannotBeRewritten(t *testing.T) {
	client := tests.New(t)
	paidDeal(t, client)

	_, err := db.Exec(client.Context(), "update wallet_entries set amount_kobo = 1")
	assertAppendOnly(t, err)
}
