package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrTalksOver = errors.New("the deal is no longer at the agreement stage")

// AcceptProposal locks a proposal's terms and opens talks on the agreement. The listing closes to developers, but
// other open proposals only wait: the deal binds nobody until both sides have signed. version is the one the
// owner read, so they can't agree to terms they haven't seen.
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

		property.Status = models.PropertyInTalks
		if err := model.Save(ctx, &property); err != nil {
			return proposal, err
		}

		deal := models.Deal{
			ProposalID:  proposal.ID,
			PropertyID:  property.ID,
			OwnerID:     property.OwnerID,
			DeveloperID: proposal.DeveloperID,
		}
		if err := model.Create(ctx, &deal); err != nil {
			return proposal, err
		}
		if err := model.Create(ctx, new(draftAgreement(ctx, deal, property, proposal))); err != nil {
			return proposal, err
		}
		if err := model.Create(ctx, &models.ActivityLog{DealID: deal.ID, ActorID: &deal.OwnerID, Action: models.ActivityTalksOpened}); err != nil {
			return proposal, err
		}

		return proposal, tellDeveloper(ctx, proposal, models.NotifyProposalAccepted,
			fmt.Sprintf("Your proposal on %q was accepted.", property.Title))
	})
}

// EndTalks cancels a deal that isn't binding yet and reopens the listing, where other proposals still wait. The
// accepted proposal closes as if its side had withdrawn it or the owner had turned it down, so the developer
// may send a new one. Money in escrow goes back to the developer's wallet.
func EndTalks(ctx context.Context, stale models.Deal, actorID int64, reason string) (models.Deal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Deal, error) {
		// The property comes first, the same order lockOpenProposal takes.
		property, err := model.Query[models.Property]().LockForUpdate().Find(ctx, stale.PropertyID)
		if err != nil {
			return stale, err
		}
		deal, err := model.Query[models.Deal]().LockForUpdate().Find(ctx, stale.ID)
		if err != nil {
			return deal, err
		}
		if deal.Status != models.DealAgreement {
			return deal, ErrTalksOver
		}
		proposal, err := model.Query[models.Proposal]().LockForUpdate().Find(ctx, deal.ProposalID)
		if err != nil {
			return deal, err
		}

		if err := refundEscrow(ctx, deal, actorID); err != nil {
			return deal, err
		}

		deal.Status = models.DealCancelled
		if err := model.Save(ctx, &deal); err != nil {
			return deal, err
		}

		property.Status = models.PropertyListed
		if err := model.Save(ctx, &property); err != nil {
			return deal, err
		}

		byOwner := actorID == deal.OwnerID
		event := models.ProposalEvent{Type: models.ProposalEventWithdrawn, Note: reason}
		proposal.Status = models.ProposalWithdrawn
		if byOwner {
			event.Type = models.ProposalEventRejected
			proposal.Status = models.ProposalRejected
			proposal.RejectReason = &reason
		}
		proposal.Record(date.Now(ctx), event)
		if err := model.Save(ctx, &proposal); err != nil {
			return deal, err
		}

		if err := model.Create(ctx, &models.ActivityLog{
			DealID:  deal.ID,
			ActorID: &actorID,
			Action:  models.ActivityTalksEnded,
			Detail:  db.NewJSON(map[string]any{"reason": reason}),
		}); err != nil {
			return deal, err
		}

		if byOwner {
			return deal, tellDeveloper(ctx, proposal, models.NotifyTalksEnded,
				fmt.Sprintf("The owner of %q ended the talks.", property.Title))
		}

		return deal, tellOwner(ctx, property, proposal, models.NotifyTalksEnded, "The developer ended the talks on %q. It's open to developers again.")
	})
}
