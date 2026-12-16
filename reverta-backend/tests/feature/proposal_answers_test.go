package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAcceptingAProposalOpensADeal(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property.State(factories.TitleVerified))
	chosen := client.Create(factories.Proposal.For("property", property), func(p *models.Proposal) {
		p.ConstructionMonths = 18
		p.UpfrontPaymentKobo = 2_000_000_000
	})
	waiting := client.Create(factories.Proposal.For("property", property))
	revising := client.Create(factories.Proposal.For("property", property).State(factories.ChangesRequested))
	withdrawn := client.Create(factories.Proposal.For("property", property).State(factories.Withdrawn))
	elsewhere := client.Create(factories.Proposal)
	owner := ownerOf(t, client, chosen)

	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/acceptance", chosen.ID), map[string]any{"version": 1}).
		AssertOK().
		AssertJSONPath("status", "accepted").
		AssertJSONPath("history.1.type", "accepted")

	client.AssertDatabaseHas("properties", map[string]any{"id": property.ID, "status": models.PropertyInDeal})
	for _, other := range []models.Proposal{waiting, revising} {
		client.AssertDatabaseHas("proposals", map[string]any{
			"id": other.ID, "status": models.ProposalRejected, "reject_reason": "Another proposal was accepted.",
		})
		client.AssertDatabaseHas("notifications", map[string]any{"user_id": other.DeveloperID, "type": models.NotifyProposalRejected})
	}
	client.ActingAs(waiting.Developer).GetJSON(fmt.Sprintf("/api/v1/proposals/%d", waiting.ID)).
		AssertJSONPath("history.0.type", "submitted").
		AssertJSONPath("history.1.type", "rejected").
		AssertJSONPath("history.1.version", float64(1)).
		AssertJSONPath("history.1.note", "Another proposal was accepted.")
	client.AssertDatabaseHas("proposals", map[string]any{"id": withdrawn.ID, "status": models.ProposalWithdrawn})
	client.AssertDatabaseHas("proposals", map[string]any{"id": elsewhere.ID, "status": models.ProposalPending})
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": chosen.DeveloperID, "type": models.NotifyProposalAccepted})

	deal, err := model.Query[models.Deal]().With("milestones", "activity").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if deal.ProposalID != chosen.ID || deal.OwnerID != owner.ID || deal.DeveloperID != chosen.DeveloperID || deal.Status != models.DealActive {
		t.Errorf("deal = %+v, want an active one between the owner and the chosen developer", deal)
	}
	if len(deal.Milestones) != 6 || deal.Milestones[0].Name != "Agreement signed" || deal.Milestones[5].Name != "Ready for leasing" {
		t.Fatalf("milestones = %+v, want the six defaults in order", deal.Milestones)
	}
	if due, want := deal.Milestones[5].DueDate, date.Today(client.Context()).AddMonths(18); due != want {
		t.Errorf("last milestone is due %v, want %v", due, want)
	}
	for i := 1; i < len(deal.Milestones); i++ {
		if deal.Milestones[i-1].DueDate.DaysUntil(deal.Milestones[i].DueDate) <= 0 {
			t.Errorf("milestone %d isn't due after the one before it", i+1)
		}
	}
	if len(deal.Activity) != 1 || deal.Activity[0].Action != models.ActivityDealOpened {
		t.Errorf("activity = %+v, want the opening", deal.Activity)
	}

	client.AssertDatabaseHas("escrow_holds", map[string]any{
		"subject_type": models.SubjectDeal,
		"subject_id":   deal.ID,
		"payer_id":     chosen.DeveloperID,
		"payee_id":     owner.ID,
		"amount_kobo":  2_000_000_000,
		"status":       models.EscrowAwaitingDeposit,
	})

	client.ActingAs(owner).GetJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID)).
		AssertJSONPath("data.0.status", "accepted").
		AssertJSONMissingPath("data.1")
}

func TestADealWithNothingUpfrontHasNoHold(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal, func(p *models.Proposal) { p.UpfrontPaymentKobo = 0 })

	client.ActingAs(ownerOf(t, client, proposal)).
		PostJSON(fmt.Sprintf("/api/v1/proposals/%d/acceptance", proposal.ID), map[string]any{"version": 1}).
		AssertOK()

	client.AssertDatabaseCount("deals", 1)
	client.AssertDatabaseCount("escrow_holds", 0)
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
