package actions

import (
	"context"
	"encoding/json"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// defaultMilestones are the stages of every build, in order.
var defaultMilestones = []string{
	"Agreement signed",
	"Approvals obtained",
	"Foundation",
	"Structure",
	"Finishing",
	"Ready for leasing",
}

const anotherAccepted = "Another proposal was accepted."

// AcceptProposal turns a proposal into a deal: the listing closes, every other open proposal is turned down, and
// the deal starts with its milestones and a hold for the upfront payment. All of it happens or none of it does.
// version is the one the owner read, so they can't agree to terms they haven't seen.
func AcceptProposal(ctx context.Context, proposal models.Proposal, version int64) (models.Proposal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Proposal, error) {
		property, proposal, err := lockOpenProposal(ctx, proposal, version)
		if err != nil {
			return proposal, err
		}

		proposal.Status = models.ProposalAccepted
		proposal.Record(date.Now(ctx), models.ProposalEvent{Type: models.ProposalEventAccepted})
		if err := model.Save(ctx, &proposal); err != nil {
			return proposal, err
		}
		if err := tellDeveloper(ctx, proposal, models.NotifyProposalAccepted,
			fmt.Sprintf("Your proposal on %q was accepted.", property.Title)); err != nil {
			return proposal, err
		}

		if err := turnDownOthers(ctx, property); err != nil {
			return proposal, err
		}

		property.Status = models.PropertyInDeal
		if err := model.Save(ctx, &property); err != nil {
			return proposal, err
		}

		return proposal, openDeal(ctx, property, proposal)
	})
}

// turnDownOthers rejects, in one query, what is still open on a property once one proposal has been accepted.
func turnDownOthers(ctx context.Context, property models.Property) error {
	now := date.Now(ctx)
	event, err := json.Marshal(models.ProposalEvent{Type: models.ProposalEventRejected, Note: anotherAccepted, At: now.UTC()})
	if err != nil {
		return err
	}

	turnedDown, err := db.Table("proposals").
		WhereEq("property_id", property.ID).
		WhereIn("status", models.OpenProposalStatuses).
		Select("id", "developer_id").
		UpdateReturning[[]models.Proposal](ctx, db.Values{
		"status":        models.ProposalRejected,
		"reject_reason": anotherAccepted,
		// Each proposal's event carries its own version.
		"history":    db.Raw("history || jsonb_build_array(?::jsonb || jsonb_build_object('version', version))", string(event)),
		"updated_at": now,
	})
	if err != nil {
		return err
	}

	notifications := make([]models.Notification, len(turnedDown))
	for i, proposal := range turnedDown {
		notifications[i] = turnedDownNotice(property, proposal)
	}

	return model.CreateMany(ctx, notifications)
}

func openDeal(ctx context.Context, property models.Property, proposal models.Proposal) error {
	deal := models.Deal{
		ProposalID:  proposal.ID,
		PropertyID:  property.ID,
		OwnerID:     property.OwnerID,
		DeveloperID: proposal.DeveloperID,
	}
	if err := model.Create(ctx, &deal); err != nil {
		return err
	}

	// Due dates are spread evenly, and the last falls on the day construction should finish.
	start := date.Today(ctx)
	days := start.DaysUntil(start.AddMonths(int(proposal.ConstructionMonths)))
	milestones := make([]models.Milestone, len(defaultMilestones))
	for i, name := range defaultMilestones {
		milestones[i] = models.Milestone{
			DealID:   deal.ID,
			Name:     name,
			Position: int64(i + 1),
			DueDate:  start.AddDays(days * (i + 1) / len(defaultMilestones)),
		}
	}
	if err := model.CreateMany(ctx, milestones); err != nil {
		return err
	}

	// A proposal may offer nothing upfront, and then there is nothing to hold.
	if proposal.UpfrontPaymentKobo > 0 {
		hold := models.EscrowHold{
			SubjectType: models.SubjectDeal,
			SubjectID:   deal.ID,
			Purpose:     models.PurposeUpfrontPayment,
			PayerID:     deal.DeveloperID,
			PayeeID:     deal.OwnerID,
			AmountKobo:  proposal.UpfrontPaymentKobo,
		}
		if err := model.Create(ctx, &hold); err != nil {
			return err
		}
	}

	return model.Create(ctx, &models.ActivityLog{DealID: deal.ID, ActorID: &deal.OwnerID, Action: models.ActivityDealOpened})
}
