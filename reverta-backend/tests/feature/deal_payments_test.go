package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/payments"
	"app/services"
	"app/tests"
)

// gateway is a payment provider that the test controls.
type gateway struct {
	payments.Sandbox
	orders  []payments.Order
	down    bool
	receipt payments.Receipt
	event   payments.Event
}

func (g *gateway) Check(context.Context, payments.Order) (payments.Receipt, error) {
	return g.receipt, nil
}

func (g *gateway) Webhook(header http.Header, _ []byte) (payments.Event, error) {
	if header.Get("X-Signed") == "" {
		return payments.Event{}, payments.ErrForged
	}

	return g.event, nil
}

func (g *gateway) Checkout(_ context.Context, order payments.Order) (string, error) {
	g.orders = append(g.orders, order)
	if g.down {
		return "", errors.New("connection refused")
	}

	return "https://checkout.test/" + order.Reference, nil
}

func useGateway(client *laraveltest.Client) *gateway {
	provider := &gateway{}
	services.From(client.Context()).Payments = payments.Gateways{Current: "test", ByName: map[string]payments.Gateway{"test": provider}}

	return provider
}

// settledDeal is one whose agreement both sides agree to, with ₦5,000,000 to pay upfront.
func settledDeal(t *testing.T, client *laraveltest.Client) (deal models.Deal, owner, developer *models.User) {
	t.Helper()
	deal, owner, developer = openTalksOver18Months(t, client)
	setUpfront(t, client, deal, 5_000_000_00)
	path := fmt.Sprintf("/api/v1/deals/%d/agreement", deal.ID)
	client.ActingAs(owner).PutJSON(path, draft(client, nil)).AssertOK()
	client.ActingAs(developer).PostJSON(path+"/approval", map[string]any{"version": 2}).AssertOK()

	return deal, owner, developer
}

func setUpfront(t *testing.T, client *laraveltest.Client, deal models.Deal, kobo int64) {
	t.Helper()
	proposal, err := model.Find[models.Proposal](client.Context(), deal.ProposalID)
	if err != nil {
		t.Fatal(err)
	}
	proposal.UpfrontPaymentKobo = kobo
	if err := model.Save(client.Context(), &proposal); err != nil {
		t.Fatal(err)
	}
}

func TestTheDeveloperOpensACheckoutForTheExactAmount(t *testing.T) {
	client := tests.New(t)
	provider := useGateway(client)
	deal, owner, developer := settledDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/payments", deal.ID)

	payment := client.ActingAs(developer).PostJSON(path, nil).AssertCreated().AssertJSONPath("status", "pending").JSON[models.Payment]()

	if len(provider.orders) != 1 {
		t.Fatalf("opened %d checkouts, want 1", len(provider.orders))
	}
	order := provider.orders[0]
	if order.AmountKobo != 5_000_000_00 || order.Email != developer.Email || order.Reference != payment.Reference {
		t.Errorf("order = %+v", order)
	}
	if want := "https://checkout.test/" + payment.Reference; payment.CheckoutURL == nil || *payment.CheckoutURL != want {
		t.Errorf("checkout_url = %v, want %s", payment.CheckoutURL, want)
	}
	client.AssertDatabaseHas("escrow_holds", map[string]any{
		"subject_id": deal.ID, "payer_id": developer.ID, "payee_id": owner.ID, "amount_kobo": 5_000_000_00, "status": models.EscrowAwaitingDeposit,
	})

	// Going back to pay opens the same checkout, so nobody pays twice.
	client.ActingAs(developer).PostJSON(path, nil).AssertCreated().AssertJSONPath("reference", payment.Reference)
	client.AssertDatabaseCount("payments", 1)
	client.AssertDatabaseCount("escrow_holds", 1)
}

func TestOnlyTheDeveloperPays(t *testing.T) {
	client := tests.New(t)
	deal, owner, _ := settledDeal(t, client)
	_, _, waiting := openTalks(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/payments", deal.ID)

	client.ActingAs(owner).PostJSON(path, nil).AssertForbidden()
	client.ActingAs(waiting.Developer).PostJSON(path, nil).AssertNotFound()
	client.AssertDatabaseCount("payments", 0)
}

func TestPaymentWaitsForBothSidesToAgree(t *testing.T) {
	client := tests.New(t)
	deal, owner, developer := settledDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)

	client.ActingAs(owner).PutJSON(path+"/agreement", draft(client, map[string]any{"version": 2, "milestones": []map[string]any{{"name": "Done", "month": 18}}})).AssertOK()
	client.ActingAs(developer).PostJSON(path+"/payments", nil).AssertStatus(409)

	client.ActingAs(developer).PostJSON(path+"/agreement/approval", map[string]any{"version": 3}).AssertOK()
	client.ActingAs(developer).PostJSON(path+"/payments", nil).AssertCreated()
}

func TestThereMustBeSomethingLeftToPay(t *testing.T) {
	client := tests.New(t)
	deal, _, developer := settledDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/payments", deal.ID)

	setUpfront(t, client, deal, 0)
	client.ActingAs(developer).PostJSON(path, nil).AssertStatus(409)

	setUpfront(t, client, deal, 5_000_000_00)
	client.ActingAs(developer).PostJSON(path, nil).AssertCreated()
	hold, err := model.Query[models.EscrowHold]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	hold.Status = models.EscrowHeld
	if err := model.Save(client.Context(), &hold); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(developer).PostJSON(path, nil).AssertStatus(409)
}

func TestACheckoutThatDidNotOpenCanBeTriedAgain(t *testing.T) {
	client := tests.New(t)
	provider := useGateway(client)
	deal, _, developer := settledDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/payments", deal.ID)

	provider.down = true
	client.ActingAs(developer).PostJSON(path, nil).AssertStatus(502)
	provider.down = false
	client.ActingAs(developer).PostJSON(path, nil).AssertCreated()

	if provider.orders[0].Reference == provider.orders[1].Reference {
		t.Error("the second try reused the first one's reference")
	}
}
