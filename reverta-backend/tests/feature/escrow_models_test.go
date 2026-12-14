package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUpfrontPaymentHoldRunsFromDeveloperToLandowner(t *testing.T) {
	client := tests.New(t)
	deal := createDeal(client)
	hold := client.Create(factories.EscrowHold.State(factories.UpfrontPaymentFor(deal, 25_000_000_00)))
	admin := client.Create(factories.User.State(factories.AsAdmin))
	client.Create(factories.EscrowEntry.State(factories.EntryOn(hold, admin)))

	loaded, err := model.Query[models.EscrowHold]().With("payer", "payee", "entries").Find(client.Context(), hold.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Payer.Role != models.Developer || loaded.Payee.Role != models.Landowner {
		t.Errorf("hold runs from %s to %s, want developer to landowner", loaded.Payer.Role, loaded.Payee.Role)
	}
	if loaded.Status != models.EscrowAwaitingDeposit {
		t.Errorf("new hold status = %s, want awaiting_deposit", loaded.Status)
	}
	if len(loaded.Entries) != 1 || loaded.Entries[0].AmountKobo != 25_000_000_00 {
		t.Errorf("entries = %+v, want one deposit of ₦25,000,000", loaded.Entries)
	}
	if loaded.IsConfirmedByBoth() {
		t.Error("a new hold should not be confirmed by either party")
	}
}

func TestDealHasOneUpfrontPaymentHold(t *testing.T) {
	client := tests.New(t)
	deal := createDeal(client)
	client.Create(factories.EscrowHold.State(factories.UpfrontPaymentFor(deal, 10_000_000_00)))

	second := factories.EscrowHold.State(factories.UpfrontPaymentFor(deal, 10_000_000_00)).Make(client.Context())

	err := model.Create(client.Context(), &second)
	if db.FailureOf(err) != db.UniqueViolation {
		t.Fatalf("second upfront hold: got %v, want a unique violation", err)
	}
}

func TestEscrowPayerCannotBeThePayee(t *testing.T) {
	client := tests.New(t)
	deal := createDeal(client)

	hold := factories.EscrowHold.State(factories.UpfrontPaymentFor(deal, 10_000_000_00)).Make(client.Context(), func(h *models.EscrowHold) {
		h.PayeeID = h.PayerID
	})

	err := model.Create(client.Context(), &hold)
	if db.FailureOf(err) != db.CheckViolation {
		t.Fatalf("payer paying themselves: got %v, want a check violation", err)
	}
}

func TestEscrowEntriesCannotBeEdited(t *testing.T) {
	client := tests.New(t)
	entry := createEscrowEntry(client)

	_, err := db.Exec(client.Context(), "update escrow_entries set amount_kobo = 1 where id = ?", entry.ID)

	assertAppendOnly(t, err)
}

func TestEscrowEntriesCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	entry := createEscrowEntry(client)

	_, err := db.Exec(client.Context(), "delete from escrow_entries where id = ?", entry.ID)

	assertAppendOnly(t, err)
}

func createDeal(client *laraveltest.Client) models.Deal {
	proposal := client.Create(factories.Proposal.State(factories.Accepted))

	return client.Create(factories.Deal.State(factories.OpenedFrom(proposal)))
}

func createEscrowEntry(client *laraveltest.Client) models.EscrowEntry {
	deal := createDeal(client)
	hold := client.Create(factories.EscrowHold.State(factories.UpfrontPaymentFor(deal, 10_000_000_00)))
	admin := client.Create(factories.User.State(factories.AsAdmin))

	return client.Create(factories.EscrowEntry.State(factories.EntryOn(hold, admin)))
}

func assertAppendOnly(t *testing.T, err error) {
	t.Helper()

	if err == nil || !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("got %v, want the append-only trigger to refuse the change", err)
	}
}
