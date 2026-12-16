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

var (
	ErrListingClosed   = errors.New("this property is no longer open to proposals")
	ErrAlreadyProposed = errors.New("the developer already has an open proposal on this property")
	ErrProposalClosed  = errors.New("this proposal is no longer open")
	ErrProposalMovedOn = errors.New("this proposal has a newer version")
	ErrSameTerms       = errors.New("the revision changes nothing")
)

// SubmitProposal records a developer's proposal and tells the owner. The property row is locked, so a proposal
// can't slip in while the owner accepts another, and a double click can't submit twice.
func SubmitProposal(ctx context.Context, propertyID, developerID int64, terms models.ProposalTerms) (models.Proposal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Proposal, error) {
		proposal := models.Proposal{PropertyID: propertyID, DeveloperID: developerID, ProposalTerms: terms, Version: 1}

		property, err := lockOpenListing(ctx, propertyID)
		if err != nil {
			return proposal, err
		}

		open, err := model.Query[models.Proposal]().
			WhereEq("property_id", propertyID).
			WhereEq("developer_id", developerID).
			WhereIn("status", models.OpenProposalStatuses).
			Exists(ctx)
		if err != nil {
			return proposal, err
		}
		if open {
			return proposal, ErrAlreadyProposed
		}

		proposal.Record(date.Now(ctx), models.ProposalEvent{Type: models.ProposalEventSubmitted, Terms: &terms})
		if err := model.Create(ctx, &proposal); err != nil {
			return proposal, err
		}

		return proposal, tellOwner(ctx, property, proposal, models.NotifyProposalReceived, "You have a new proposal on %q.")
	})
}

// ReviseProposal replaces an open proposal's terms with a new version and hands it back to the owner. version is
// the one the developer was editing.
func ReviseProposal(ctx context.Context, proposal models.Proposal, version int64, terms models.ProposalTerms) (models.Proposal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Proposal, error) {
		property, proposal, err := lockOpenProposal(ctx, proposal, version)
		if err != nil {
			return proposal, err
		}
		if proposal.ProposalTerms.Equal(terms) {
			return proposal, ErrSameTerms
		}

		proposal.ProposalTerms = terms
		proposal.Version++
		proposal.Status = models.ProposalPending
		proposal.Record(date.Now(ctx), models.ProposalEvent{Type: models.ProposalEventRevised, Terms: &terms})
		if err := model.Save(ctx, &proposal); err != nil {
			return proposal, err
		}

		return proposal, tellOwner(ctx, property, proposal, models.NotifyProposalRevised, "A developer revised their proposal on %q.")
	})
}

// RequestProposalChanges sends a proposal back to the developer with the owner's note. version is the one the
// owner read, so a note can't land on terms they haven't seen.
func RequestProposalChanges(ctx context.Context, proposal models.Proposal, version int64, note string) (models.Proposal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Proposal, error) {
		property, proposal, err := lockOpenProposal(ctx, proposal, version)
		if err != nil {
			return proposal, err
		}

		proposal.Status = models.ProposalChangesRequested
		proposal.Record(date.Now(ctx), models.ProposalEvent{Type: models.ProposalEventChangesRequested, Note: note})
		if err := model.Save(ctx, &proposal); err != nil {
			return proposal, err
		}

		return proposal, tellDeveloper(ctx, proposal, models.NotifyProposalChangesRequested,
			fmt.Sprintf("The owner of %q asked for changes to your proposal.", property.Title))
	})
}

// RejectProposal turns an open proposal down for good. The developer may still send a new one.
func RejectProposal(ctx context.Context, proposal models.Proposal, version int64, reason *string) (models.Proposal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Proposal, error) {
		property, proposal, err := lockOpenProposal(ctx, proposal, version)
		if err != nil {
			return proposal, err
		}
		if err := turnDown(ctx, property, proposal, reason); err != nil {
			return proposal, err
		}

		return model.Query[models.Proposal]().Find(ctx, proposal.ID)
	})
}

func turnDown(ctx context.Context, property models.Property, proposal models.Proposal, reason *string) error {
	event := models.ProposalEvent{Type: models.ProposalEventRejected}
	if reason != nil {
		event.Note = *reason
	}

	proposal.Status = models.ProposalRejected
	proposal.RejectReason = reason
	proposal.Record(date.Now(ctx), event)
	if err := model.Save(ctx, &proposal); err != nil {
		return err
	}

	return model.Create(ctx, new(turnedDownNotice(property, proposal)))
}

func turnedDownNotice(property models.Property, proposal models.Proposal) models.Notification {
	return developerNotice(proposal, models.NotifyProposalRejected, fmt.Sprintf("Your proposal on %q was turned down.", property.Title))
}

// WithdrawProposal takes back a proposal that is still open. The row is locked against an answer arriving at
// the same moment.
func WithdrawProposal(ctx context.Context, proposalID int64) (models.Proposal, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Proposal, error) {
		proposal, err := model.Query[models.Proposal]().LockForUpdate().Find(ctx, proposalID)
		if err != nil {
			return proposal, err
		}
		if !proposal.IsOpen() {
			return proposal, ErrProposalClosed
		}

		proposal.Status = models.ProposalWithdrawn
		proposal.Record(date.Now(ctx), models.ProposalEvent{Type: models.ProposalEventWithdrawn})

		return proposal, model.Save(ctx, &proposal)
	})
}

func lockOpenListing(ctx context.Context, propertyID int64) (models.Property, error) {
	property, err := model.Query[models.Property]().LockForUpdate().Find(ctx, propertyID)
	if err == nil && !property.IsOpenToDevelopers() {
		err = ErrListingClosed
	}

	return property, err
}

// lockOpenProposal locks the property before the proposal. Everything that needs both must take them in that
// order, or two requests could each wait on the other.
func lockOpenProposal(ctx context.Context, stale models.Proposal, version int64) (models.Property, models.Proposal, error) {
	property, listingErr := lockOpenListing(ctx, stale.PropertyID)
	if listingErr != nil && !errors.Is(listingErr, ErrListingClosed) {
		return property, stale, listingErr
	}

	proposal, err := model.Query[models.Proposal]().LockForUpdate().Find(ctx, stale.ID)
	switch {
	case err != nil:
		return property, proposal, err
	case !proposal.IsOpen():
		return property, proposal, ErrProposalClosed
	case listingErr != nil:
		return property, proposal, listingErr
	case proposal.Version != version:
		return property, proposal, ErrProposalMovedOn
	}

	return property, proposal, nil
}

func tellOwner(ctx context.Context, property models.Property, proposal models.Proposal, kind, message string) error {
	return model.Create(ctx, &models.Notification{
		UserID:  property.OwnerID,
		Type:    kind,
		Message: fmt.Sprintf(message, property.Title),
		Link:    new(fmt.Sprintf("/owner/properties/%d/proposals/%d", property.ID, proposal.ID)),
	})
}

func tellDeveloper(ctx context.Context, proposal models.Proposal, kind, message string) error {
	return model.Create(ctx, new(developerNotice(proposal, kind, message)))
}

func developerNotice(proposal models.Proposal, kind, message string) models.Notification {
	return models.Notification{
		UserID:  proposal.DeveloperID,
		Type:    kind,
		Message: message,
		Link:    new(fmt.Sprintf("/dev/proposals/%d", proposal.ID)),
	}
}
