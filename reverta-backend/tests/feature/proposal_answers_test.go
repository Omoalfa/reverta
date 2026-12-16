package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAcceptingAProposalOpensTalks(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property.State(factories.TitleVerified))
	chosen := client.Create(factories.Proposal.For("property", property))
	waiting := client.Create(factories.Proposal.For("property", property))
	owner := ownerOf(t, client, chosen)

	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/acceptance", chosen.ID), map[string]any{"version": 1}).
		AssertOK().
		AssertJSONPath("status", "accepted").
		AssertJSONPath("history.1.type", "accepted")

	client.AssertDatabaseHas("properties", map[string]any{"id": property.ID, "status": models.PropertyInTalks})
	client.AssertDatabaseHas("proposals", map[string]any{"id": waiting.ID, "status": models.ProposalPending})
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": chosen.DeveloperID, "type": models.NotifyProposalAccepted})

	deal, err := model.Query[models.Deal]().With("milestones", "activity").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if deal.ProposalID != chosen.ID || deal.OwnerID != owner.ID || deal.DeveloperID != chosen.DeveloperID || deal.Status != models.DealAgreement {
		t.Errorf("deal = %+v, want talks between the owner and the chosen developer", deal)
	}
	if len(deal.Activity) != 1 || deal.Activity[0].Action != models.ActivityTalksOpened {
		t.Errorf("activity = %+v, want the opening", deal.Activity)
	}
	if len(deal.Milestones) != 0 {
		t.Errorf("milestones = %+v, want none before both sides sign", deal.Milestones)
	}
	client.AssertDatabaseCount("escrow_holds", 0)
}

func TestOtherProposalsWaitDuringTalks(t *testing.T) {
	client := tests.New(t)
	deal, _, waiting := openTalks(t, client)
	newcomer := client.Create(factories.User.State(factories.AsDeveloper))

	client.ActingAs(&newcomer).GetJSON(fmt.Sprintf("/api/v1/properties/%d", deal.PropertyID)).AssertNotFound()
	client.ActingAs(waiting.Developer).
		PutJSON(fmt.Sprintf("/api/v1/proposals/%d", waiting.ID), offer(map[string]any{"version": 1})).
		AssertStatus(409)
	client.ActingAs(waiting.Developer).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/withdrawal", waiting.ID), nil).AssertOK()
}

func TestOnlyOneProposalPerPropertyIsAccepted(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property.State(factories.TitleVerified))
	first := client.Create(factories.Proposal.For("property", property))
	second := client.Create(factories.Proposal.For("property", property))
	owner := ownerOf(t, client, first)

	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/acceptance", first.ID), map[string]any{"version": 1}).AssertOK()
	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/acceptance", second.ID), map[string]any{"version": 1}).AssertStatus(409)
	client.AssertDatabaseCount("deals", 1)
}

func TestOwnersAnswerTheVersionTheyRead(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	owner := ownerOf(t, client, proposal)
	path := fmt.Sprintf("/api/v1/proposals/%d", proposal.ID)
	client.ActingAs(proposal.Developer).PutJSON(path, offer(map[string]any{"version": 1})).AssertOK()

	for _, answer := range []string{"/acceptance", "/rejection"} {
		client.ActingAs(owner).PostJSON(path+answer, map[string]any{"version": 1}).AssertStatus(409)
		client.ActingAs(owner).PostJSON(path+answer, nil).AssertInvalid("version")
	}
	client.AssertDatabaseHas("proposals", map[string]any{"id": proposal.ID, "status": models.ProposalPending})
	client.AssertDatabaseCount("deals", 0)

	client.ActingAs(owner).PostJSON(path+"/acceptance", map[string]any{"version": 2}).AssertOK()
}

func TestOwnersTurnDownAProposal(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property.State(factories.TitleVerified))
	explained := client.Create(factories.Proposal.For("property", property))
	unexplained := client.Create(factories.Proposal.For("property", property))
	owner := ownerOf(t, client, explained)

	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/rejection", explained.ID), map[string]any{"version": 1, "reason": " The lease is too long. "}).
		AssertOK().
		AssertJSONPath("status", "rejected").
		AssertJSONPath("reject_reason", "The lease is too long.").
		AssertJSONPath("history.1.note", "The lease is too long.")
	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/rejection", unexplained.ID), map[string]any{"version": 1}).
		AssertOK().
		AssertJSONPath("reject_reason", nil)

	client.AssertDatabaseHas("properties", map[string]any{"id": property.ID, "status": models.PropertyListed})
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": explained.DeveloperID, "type": models.NotifyProposalRejected})

	client.ActingAs(explained.Developer).PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(nil)).AssertCreated()
}

func TestOnlyThePropertysOwnerAnswers(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	stranger := client.Create(factories.User)

	for _, answer := range []string{"acceptance", "rejection"} {
		path := fmt.Sprintf("/api/v1/proposals/%d/%s", proposal.ID, answer)
		client.ActingAs(proposal.Developer).PostJSON(path, map[string]any{"version": 1}).AssertForbidden()
		client.ActingAs(&stranger).PostJSON(path, map[string]any{"version": 1}).AssertNotFound()
	}
	client.AssertDatabaseHas("proposals", map[string]any{"id": proposal.ID, "status": models.ProposalPending})
}
