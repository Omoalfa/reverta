package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrListingClosed    = errors.New("this property is no longer open to proposals")
	ErrAlreadyProposed  = errors.New("the developer already has a pending proposal on this property")
	ErrProposalAnswered = errors.New("this proposal is no longer pending")
)

// SubmitProposal records a developer's proposal and tells the owner. The property row is locked, so a proposal
// can't slip in while the owner accepts another, and a double click can't submit twice.
func SubmitProposal(ctx context.Context, proposal models.Proposal) (models.Proposal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Proposal, error) {
		property, err := model.Query[models.Property]().LockForUpdate().Find(ctx, proposal.PropertyID)
		if err != nil {
			return proposal, err
		}
		if !property.IsOpenToDevelopers() {
			return proposal, ErrListingClosed
		}

		pending, err := model.Query[models.Proposal]().
			WhereEq("property_id", property.ID).
			WhereEq("developer_id", proposal.DeveloperID).
			WhereEq("status", models.ProposalPending).
			Exists(ctx)
		if err != nil {
			return proposal, err
		}
		if pending {
			return proposal, ErrAlreadyProposed
		}

		if err := model.Create(ctx, &proposal); err != nil {
			return proposal, err
		}

		return proposal, model.Create(ctx, &models.Notification{
			UserID:  property.OwnerID,
			Type:    models.NotifyProposalReceived,
			Message: fmt.Sprintf("You have a new proposal on %q.", property.Title),
			Link:    new(fmt.Sprintf("/owner/properties/%d", property.ID)),
		})
	})
}

// WithdrawProposal takes back a proposal the owner hasn't answered. The row is locked against an answer
// arriving at the same moment.
func WithdrawProposal(ctx context.Context, proposalID int64) (models.Proposal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Proposal, error) {
		proposal, err := model.Query[models.Proposal]().LockForUpdate().Find(ctx, proposalID)
		if err != nil {
			return proposal, err
		}
		if !proposal.IsPending() {
			return proposal, ErrProposalAnswered
		}

		proposal.Status = models.ProposalWithdrawn

		return proposal, model.Save(ctx, &proposal)
	})
}
