package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// openTalks has the owner accept a proposal while another waits on the same property.
func openTalks(t *testing.T, client *laraveltest.Client) (deal models.Deal, accepted, waiting models.Proposal) {
	t.Helper()
	property := client.Create(factories.Property.State(factories.TitleVerified))
	accepted = client.Create(factories.Proposal.For("property", property))
	waiting = client.Create(factories.Proposal.For("property", property))
	client.ActingAs(ownerOf(t, client, accepted)).
		PostJSON(fmt.Sprintf("/api/v1/proposals/%d/acceptance", accepted.ID), map[string]any{"version": 1}).
		AssertOK()

	deal, err := model.Query[models.Deal]().WhereEq("proposal_id", accepted.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return deal, accepted, waiting
}

func TestTheOwnerEndsTalks(t *testing.T) {
	client := tests.New(t)
	deal, accepted, waiting := openTalks(t, client)
	owner := ownerOf(t, client, accepted)

	client.ActingAs(owner).
		PostJSON(fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID), map[string]any{"reason": " We can't agree on a start date. "}).
		AssertOK().
		AssertJSONPath("status", "cancelled")

	client.AssertDatabaseHas("properties", map[string]any{"id": deal.PropertyID, "status": models.PropertyListed})
	client.AssertDatabaseHas("proposals", map[string]any{
		"id": accepted.ID, "status": models.ProposalRejected, "reject_reason": "We can't agree on a start date.",
	})
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": accepted.DeveloperID, "type": models.NotifyTalksEnded})
	client.AssertDatabaseHas("activity_logs", map[string]any{"deal_id": deal.ID, "actor_id": owner.ID, "action": models.ActivityTalksEnded})

	// The property is free again: the owner can turn to the proposal that waited.
	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/acceptance", waiting.ID), map[string]any{"version": 1}).AssertOK()
	client.AssertDatabaseCount("deals", 2)
}

func TestTheDeveloperEndsTalks(t *testing.T) {
	client := tests.New(t)
	deal, accepted, _ := openTalks(t, client)

	client.ActingAs(accepted.Developer).
		PostJSON(fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID), map[string]any{"reason": "The tenants can't leave in time."}).
		AssertOK()

	client.ActingAs(accepted.Developer).GetJSON(fmt.Sprintf("/api/v1/proposals/%d", accepted.ID)).
		AssertJSONPath("status", "withdrawn").
		AssertJSONPath("reject_reason", nil).
		AssertJSONPath("history.2.type", "withdrawn").
		AssertJSONPath("history.2.note", "The tenants can't leave in time.")
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": deal.OwnerID, "type": models.NotifyTalksEnded})

	client.ActingAs(accepted.Developer).PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", deal.PropertyID), offer(nil)).AssertCreated()
}

func TestTalksEndOnceAndOnlyBeforeSigning(t *testing.T) {
	client := tests.New(t)
	deal, accepted, _ := openTalks(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID)
	because := map[string]any{"reason": "Changed my mind."}

	deal.Status = models.DealActive
	if err := model.Save(client.Context(), &deal); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(accepted.Developer).PostJSON(path, because).AssertStatus(409)

	deal.Status = models.DealAgreement
	if err := model.Save(client.Context(), &deal); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(accepted.Developer).PostJSON(path, nil).AssertInvalid("reason")
	client.ActingAs(accepted.Developer).PostJSON(path, because).AssertOK()
	client.ActingAs(accepted.Developer).PostJSON(path, because).AssertStatus(409)
}

func TestOnlyTheTwoSidesEndTalks(t *testing.T) {
	client := tests.New(t)
	deal, _, waiting := openTalks(t, client)

	client.ActingAs(waiting.Developer).
		PostJSON(fmt.Sprintf("/api/v1/deals/%d/cancellation", deal.ID), map[string]any{"reason": "Pick me."}).
		AssertNotFound()
	client.AssertDatabaseHas("deals", map[string]any{"id": deal.ID, "status": models.DealAgreement})
}

func TestBothSidesFindTheirWayToTheDeal(t *testing.T) {
	client := tests.New(t)
	deal, accepted, waiting := openTalks(t, client)

	client.ActingAs(ownerOf(t, client, accepted)).GetJSON(fmt.Sprintf("/api/v1/properties/%d", deal.PropertyID)).
		AssertJSONPath("deal_id", float64(deal.ID))
	client.ActingAs(accepted.Developer).GetJSON(fmt.Sprintf("/api/v1/proposals/%d", accepted.ID)).
		AssertJSONPath("deal_id", float64(deal.ID))
	client.ActingAs(waiting.Developer).GetJSON(fmt.Sprintf("/api/v1/proposals/%d", waiting.ID)).
		AssertJSONMissingPath("deal_id")
}
