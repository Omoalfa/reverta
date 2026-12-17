package feature_test

import (
	"fmt"
	"net/url"
	"reflect"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/documents"
	"app/handlers/deals"
	"app/models"
	"app/payments"
	"app/tests"
)

var because = map[string]any{"reason": "I changed my mind."}

func signedCopy(client *laraveltest.Client, owner *models.User, deal models.Deal) *webtest.Response {
	return client.ActingAs(owner).Upload(fmt.Sprintf("/api/v1/deals/%d/signed-copies", deal.ID), nil,
		webtest.File{Field: "document", Name: "signed.pdf", Content: pdf})
}

func TestTheOwnerUploadsTheSignedCopyThenConfirms(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, deal, _, owner, developer := paidDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)
	signature := map[string]any{"version": 2}

	// There's nothing to confirm without the paper.
	client.ActingAs(owner).PostJSON(path+"/owner-signature", signature).AssertStatus(409)
	signedCopy(client, owner, deal).AssertCreated().AssertJSONPath("documents.0.original_name", "signed.pdf")
	client.ActingAs(owner).PostJSON(path+"/owner-signature", map[string]any{"version": 1}).AssertStatus(409)
	client.ActingAs(owner).PostJSON(path+"/owner-signature", signature).AssertOK()
	client.ActingAs(owner).PostJSON(path+"/owner-signature", signature).AssertOK()

	client.AssertDatabaseMissing("agreements", map[string]any{"deal_id": deal.ID, "owner_signed_at": nil})
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": developer.ID, "type": models.NotifyOwnerSigned})
	client.AssertDatabaseHas("activity_logs", map[string]any{"deal_id": deal.ID, "action": models.ActivityOwnerSigned})
	// It takes both sides: the money and the deal wait.
	client.AssertDatabaseHas("deals", map[string]any{"id": deal.ID, "status": models.DealAgreement})
	assertMoney(t, client, developer, 5_000_000_00, 0)

	// The developer can open the copy they're about to rely on.
	view := client.ActingAs(developer).GetJSON(path).AssertOK().JSON[deals.DealView]()
	client.Get(localPath(t, view.Documents[0].URL)).AssertOK()
}

func TestNobodySignsBeforeTheMoneyIsSafe(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	provider, deal, payment, owner, _ := checkout(t, client)
	signedCopy(client, owner, deal).AssertStatus(409)

	provider.receipt = paidInFull
	provider.send(client, payments.PaymentSucceeded, payment.Reference).AssertOK()
	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()
	signedCopy(client, owner, deal).AssertStatus(409)
}

func TestADealWithNothingToPayGoesStraightToSigning(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	deal, owner, _ := settledDeal(t, client)
	setUpfront(t, client, deal, 0)

	signedCopy(client, owner, deal).AssertCreated()
	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/deals/%d/owner-signature", deal.ID), map[string]any{"version": 2}).AssertOK()
}

func TestOnlyTheOwnerHandlesTheSignedCopy(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, deal, _, owner, developer := paidDeal(t, client)
	_, _, waiting := openTalks(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)

	signedCopy(client, developer, deal).AssertForbidden()
	signedCopy(client, waiting.Developer, deal).AssertNotFound()
	signedCopy(client, owner, deal).AssertCreated()
	client.ActingAs(developer).PostJSON(path+"/owner-signature", map[string]any{"version": 2}).AssertForbidden()
	client.ActingAs(developer).DeleteJSON(path + "/owner-signature").AssertForbidden()
}

func TestTheTermsFreezeWhileASignedCopyIsOnFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, deal, _, owner, developer := paidDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)
	change := draft(client, map[string]any{"version": 2, "milestones": []map[string]any{{"name": "Done", "month": 18}}})

	copied := signedCopy(client, owner, deal).AssertCreated().JSON[deals.DealView]().Documents[0]
	client.ActingAs(developer).PutJSON(path+"/agreement", change).AssertStatus(409)

	// Once confirmed, the copy stays until the owner takes that back.
	client.ActingAs(owner).PostJSON(path+"/owner-signature", map[string]any{"version": 2}).AssertOK()
	client.ActingAs(owner).DeleteJSON(path + "/signed-copies/" + copied.Key).AssertStatus(409)
	signedCopy(client, owner, deal).AssertStatus(409)
	client.ActingAs(owner).DeleteJSON(path + "/owner-signature").AssertOK()
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": developer.ID, "type": models.NotifyOwnerUnsigned})

	client.ActingAs(owner).DeleteJSON(path+"/signed-copies/"+copied.Key).AssertOK().AssertJSONCount("documents", 0)
	client.Disk("local").AssertMissing(copied.Path())
	client.ActingAs(developer).PutJSON(path+"/agreement", change).AssertOK()
}

func TestTheDeveloperCannotTakeTheMoneyBackOnceTheOwnerSigned(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, deal, _, owner, developer := paidDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)
	signedCopy(client, owner, deal).AssertCreated()
	client.ActingAs(owner).PostJSON(path+"/owner-signature", map[string]any{"version": 2}).AssertOK()

	client.TravelTo(time.Now().AddDate(0, 0, 15))
	client.ActingAs(developer).PostJSON(path+"/cancellation", because).AssertStatus(409)
	assertMoney(t, client, developer, 5_000_000_00, 0)

	client.ActingAs(owner).PostJSON(path+"/cancellation", because).AssertOK()
	assertMoney(t, client, developer, 0, 5_000_000_00)
}

// ownerSigned is a paid deal whose owner has uploaded the signed copy and confirmed.
func ownerSigned(t *testing.T, client *laraveltest.Client) (provider *gateway, deal models.Deal, payment models.Payment, owner, developer *models.User) {
	t.Helper()
	provider, deal, payment, owner, developer = paidDeal(t, client)
	signedCopy(client, owner, deal).AssertCreated()
	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/deals/%d/owner-signature", deal.ID), map[string]any{"version": 2}).AssertOK()

	return provider, deal, payment, owner, developer
}

func TestTheDevelopersConfirmationBindsTheDeal(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, deal, _, owner, developer := ownerSigned(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)
	rival := client.Create(factories.Proposal, func(p *models.Proposal) { p.PropertyID = deal.PropertyID })
	text := client.ActingAs(owner).GetJSON(path + "/agreement/document").JSON[documents.Document]()

	client.ActingAs(owner).GetJSON(path).AssertJSONMissingPath("developer.phone").AssertJSONMissingPath("developer.email")

	client.ActingAs(developer).PostJSON(path+"/developer-signature", map[string]any{"version": 2, "release_kobo": 5_000_000_00}).
		AssertOK().AssertJSONPath("status", "active").AssertJSONPath("escrow.status", "released").AssertJSONPath("owner.phone", owner.Phone).AssertJSONPath("owner.email", owner.Email)

	// The owner has the money, and not a kobo is missing.
	client.ActingAs(owner).GetJSON("/api/v1/wallet").AssertJSONPath("balance_kobo", float64(5_000_000_00)).AssertJSONPath("entries.data.0.type", "release")
	client.ActingAs(developer).GetJSON("/api/v1/wallet").AssertJSONPath("balance_kobo", float64(0))
	assertBooks(t, client, models.Books{InUsersKobo: 5_000_000_00, ReceivedKobo: 5_000_000_00})

	ctx := client.Context()
	bound, err := model.Query[models.Deal]().With("agreement", "milestones", "proposal").Find(ctx, deal.ID)
	if err != nil {
		t.Fatal(err)
	}
	start := *bound.Agreement.CommencementDate
	if *bound.LeaseStart != start || *bound.LeaseEnd != start.AddYears(int(bound.Proposal.LeaseYears)).AddDays(-1) {
		t.Errorf("lease = %v to %v, want it to start on %v", bound.LeaseStart, bound.LeaseEnd, start)
	}
	if len(bound.Milestones) != len(bound.Agreement.Milestones.V) {
		t.Fatalf("%d milestones, want %d", len(bound.Milestones), len(bound.Agreement.Milestones.V))
	}
	for i, planned := range bound.Agreement.Milestones.V {
		client.AssertDatabaseHas("milestones", map[string]any{
			"deal_id": deal.ID, "position": i + 1, "name": planned.Name, "due_date": start.AddMonths(int(planned.Month)).String(), "status": models.MilestonePending,
		})
	}
	client.AssertDatabaseHas("properties", map[string]any{"id": deal.PropertyID, "status": models.PropertyInDeal})

	lost, err := model.Find[models.Proposal](ctx, rival.ID)
	if err != nil {
		t.Fatal(err)
	}
	if last := lost.History.V[len(lost.History.V)-1]; lost.Status != models.ProposalRejected || last.Type != models.ProposalEventRejected || last.Version != lost.Version {
		t.Errorf("the other proposal is %s with %+v, want it turned down", lost.Status, last)
	}
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": rival.DeveloperID, "type": models.NotifyProposalRejected})
	for _, side := range []*models.User{owner, developer} {
		client.AssertDatabaseHas("notifications", map[string]any{"user_id": side.ID, "type": models.NotifyDealBound})
	}

	// What was signed stays as it was, and nothing undoes it.
	owner.Name = "Someone Else"
	if err := model.Save(ctx, owner); err != nil {
		t.Fatal(err)
	}
	if kept := client.ActingAs(owner).GetJSON(path + "/agreement/document").JSON[documents.Document](); !reflect.DeepEqual(kept, text) {
		t.Error("the signed text changed")
	}
	client.ActingAs(developer).PostJSON(path+"/developer-signature", map[string]any{"version": 2, "release_kobo": 5_000_000_00}).AssertStatus(409)
	client.ActingAs(owner).DeleteJSON(path + "/owner-signature").AssertStatus(409)
	client.ActingAs(owner).PostJSON(path+"/cancellation", because).AssertStatus(409)
}

func TestNothingIsReleasedByMistake(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, deal, _, owner, developer := paidDeal(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/developer-signature", deal.ID)
	right := map[string]any{"version": 2, "release_kobo": 5_000_000_00}

	client.ActingAs(developer).PostJSON(path, right).AssertStatus(409)
	signedCopy(client, owner, deal).AssertCreated()
	client.ActingAs(developer).PostJSON(path, right).AssertStatus(409)
	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/deals/%d/owner-signature", deal.ID), map[string]any{"version": 2}).AssertOK()

	client.ActingAs(owner).PostJSON(path, right).AssertForbidden()
	client.ActingAs(developer).PostJSON(path, map[string]any{"version": 1, "release_kobo": 5_000_000_00}).AssertStatus(409)
	client.ActingAs(developer).PostJSON(path, map[string]any{"version": 2, "release_kobo": 5_000_000}).AssertStatus(409)
	client.ActingAs(developer).PostJSON(path, map[string]any{"version": 2}).AssertUnprocessable()
	assertMoney(t, client, developer, 5_000_000_00, 0)
	client.AssertDatabaseCount("milestones", 0)
}

func TestADealWithNothingToReleaseStillBinds(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	deal, owner, developer := settledDeal(t, client)
	setUpfront(t, client, deal, 0)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)
	signedCopy(client, owner, deal).AssertCreated()
	client.ActingAs(owner).PostJSON(path+"/owner-signature", map[string]any{"version": 2}).AssertOK()

	client.ActingAs(developer).PostJSON(path+"/developer-signature", map[string]any{"version": 2, "release_kobo": 0}).AssertOK().AssertJSONPath("status", "active")
	client.AssertDatabaseCount("wallet_entries", 0)
}

func TestAWrongCopyGivesTheOwnerHalfTheTime(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"ESCROW_DAYS": "10"}))
	admin := client.Create(factories.User.State(factories.AsAdmin))
	_, deal, _, owner, developer := ownerSigned(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)
	review := fmt.Sprintf("/admin/deals/%d/signed-copy-review", deal.ID)
	verdict := url.Values{"outcome": {"wrong"}, "note": {"It's a blank page."}}

	client.ActingAs(owner).PostJSON(path+"/signed-copy-report", map[string]any{"problem": "x"}).AssertForbidden()
	client.ActingAs(developer).PostJSON(path+"/signed-copy-report", map[string]any{"problem": "It's a blank page."}).AssertCreated()
	client.ActingAs(developer).PostJSON(path+"/signed-copy-report", map[string]any{"problem": "Again."}).AssertStatus(409)
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": admin.ID, "type": models.NotifyCopyReported})
	client.ActingAs(&admin).Get("/admin").AssertProp("stats.copy_reports", 1)
	client.ActingAs(&admin).Get("/admin/escrow").AssertOK().
		AssertProp("copy_reports.0.deal_id", deal.ID).
		AssertProp("copy_reports.0.problem", "It's a blank page.").
		AssertProp("copy_reports.0.files.0.original_name", "signed.pdf")

	// The normal time is long gone, so the owner's half starts from the decision.
	decided := time.Now().AddDate(0, 0, 20)
	client.TravelTo(decided)
	client.ActingAs(owner).Post(review, verdict).AssertForbidden()
	client.ActingAs(&admin).Post(review, verdict).AssertRedirect("/admin/escrow")
	client.ActingAs(&admin).Post(review, verdict).AssertInvalid("outcome")
	client.ActingAs(owner).GetJSON(path).AssertJSONPath("agreement.owner_signed_at", nil).AssertJSONPath("agreement.copy_problem", "It's a blank page.")

	client.TravelTo(decided.AddDate(0, 0, 4))
	client.ActingAs(developer).PostJSON(path+"/cancellation", because).AssertStatus(409)
	client.TravelTo(decided.AddDate(0, 0, 6))
	client.ActingAs(developer).PostJSON(path+"/cancellation", because).AssertOK()
	assertMoney(t, client, developer, 0, 5_000_000_00)
}

func TestAReportCanEndWithoutACancellation(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User.State(factories.AsAdmin))
	_, deal, _, owner, developer := ownerSigned(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)
	problem := map[string]any{"problem": "Page 3 is missing."}

	// The admin finds nothing wrong.
	client.ActingAs(developer).PostJSON(path+"/signed-copy-report", problem).AssertCreated()
	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/deals/%d/signed-copy-review", deal.ID), url.Values{"outcome": {"fine"}, "note": {"All there."}}).AssertRedirect("/admin/escrow")
	client.AssertDatabaseMissing("agreements", map[string]any{"deal_id": deal.ID, "owner_signed_at": nil})

	// The owner puts it right before the admin looks.
	client.ActingAs(developer).PostJSON(path+"/signed-copy-report", problem).AssertCreated()
	client.ActingAs(owner).DeleteJSON(path+"/owner-signature").AssertOK().AssertJSONPath("agreement.copy_reported_at", nil)
	client.ActingAs(&admin).Get("/admin").AssertProp("stats.copy_reports", 0)
}

func TestABankThatTakesBackReleasedMoneyLeavesTheDeveloperOwing(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User.State(factories.AsAdmin))
	provider, deal, payment, owner, developer := ownerSigned(t, client)
	client.ActingAs(developer).PostJSON(fmt.Sprintf("/api/v1/deals/%d/developer-signature", deal.ID), map[string]any{"version": 2, "release_kobo": 5_000_000_00}).AssertOK()

	provider.send(client, payments.PaymentDisputed, payment.Reference).AssertOK()
	closeDispute(client, &admin, payment, "lost")

	client.ActingAs(owner).GetJSON("/api/v1/wallet").AssertJSONPath("balance_kobo", float64(5_000_000_00))
	client.ActingAs(developer).GetJSON("/api/v1/wallet").AssertJSONPath("balance_kobo", float64(-5_000_000_00))
	assertBooks(t, client, models.Books{})
}
