package actions

import (
	"context"
	"encoding/json"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/documents"
	"app/models"
)

var (
	ErrOwnerNotSigned = errors.New("the owner hasn't confirmed the signing yet")
	ErrWrongRelease   = errors.New("the amount to release isn't the one in escrow")
)

// anotherSigned is the reason other developers get once a deal binds.
const anotherSigned = "The owner has signed an agreement with another developer."

// ConfirmDeveloperSigning is the last step of the talks, and can't be undone. It binds the deal, releases the escrow to the owner's
// wallet, starts the milestones and turns down every other open proposal. releaseKobo is what the developer understood they
// were releasing: if that isn't the amount held, nothing happens.
func ConfirmDeveloperSigning(ctx context.Context, stale models.Deal, version, releaseKobo int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// The property comes first, the same order lockOpenProposal takes.
		property, err := model.Query[models.Property]().LockForUpdate().Find(ctx, stale.PropertyID)
		if err != nil {
			return err
		}
		deal, agreement, err := lockForSigning(ctx, stale.ID)
		switch {
		case err != nil:
			return err
		case agreement.OwnerSignedAt == nil:
			return ErrOwnerNotSigned
		case agreement.Version != version:
			return ErrAgreementMovedOn
		}
		deal, err = model.Query[models.Deal]().With("proposal", "property", "owner", "developer", "agreement").Find(ctx, deal.ID)
		if err != nil {
			return err
		}
		if deal.Proposal.UpfrontPaymentKobo != releaseKobo {
			return ErrWrongRelease
		}

		// Reverta's wording may change later, but not what these two signed.
		text, err := json.Marshal(documents.Agreement(deal))
		if err != nil {
			return err
		}
		agreement.SignedText = new(db.NewJSON(json.RawMessage(text)))
		agreement.DeveloperSignedAt = new(date.Now(ctx))
		agreement.ClearReport()
		if err := model.Save(ctx, &agreement); err != nil {
			return err
		}

		if err := releaseEscrow(ctx, deal, agreement); err != nil {
			return err
		}

		start := *agreement.CommencementDate
		deal.Status = models.DealActive
		deal.LeaseStart = &start
		deal.LeaseEnd = new(models.LeaseEnd(start, deal.Proposal.LeaseYears))
		if err := model.Save(ctx, &deal); err != nil {
			return err
		}
		property.Status = models.PropertyInDeal
		if err := model.Save(ctx, &property); err != nil {
			return err
		}

		milestones := make([]models.Milestone, len(agreement.Milestones.V))
		for i, planned := range agreement.Milestones.V {
			milestones[i] = models.Milestone{
				DealID: deal.ID, Name: planned.Name, Position: int64(i + 1), DueDate: start.AddMonths(int(planned.Month)),
			}
		}
		if err := model.CreateMany(ctx, milestones); err != nil {
			return err
		}
		if err := turnDownOthers(ctx, property); err != nil {
			return err
		}

		if err := model.Create(ctx, &models.ActivityLog{DealID: deal.ID, ActorID: &deal.DeveloperID, Action: models.ActivityDealBound}); err != nil {
			return err
		}
		for _, side := range []int64{deal.OwnerID, deal.DeveloperID} {
			if err := tellSide(ctx, deal, side, models.NotifyDealBound, "The agreement on %q is signed by both sides. The deal is now binding.", dealLink(deal)); err != nil {
				return err
			}
		}

		return nil
	})
}

// releaseEscrow pays the owner from a deal's held money, now that both sides have confirmed. The caller holds the lock on the deal and
// has checked that the money is there.
func releaseEscrow(ctx context.Context, deal models.Deal, agreement models.Agreement) error {
	if deal.Proposal.UpfrontPaymentKobo == 0 {
		return nil
	}
	found, err := deal.UpfrontHold(ctx)
	if err != nil {
		return err
	}
	hold, err := model.Query[models.EscrowHold]().LockForUpdate().Find(ctx, found.ID)
	if err != nil {
		return err
	}

	hold.Status = models.EscrowReleased
	hold.PayeeConfirmedAt, hold.PayerConfirmedAt = agreement.OwnerSignedAt, agreement.DeveloperSignedAt
	hold.ReleasedAt = agreement.DeveloperSignedAt
	if err := model.Save(ctx, &hold); err != nil {
		return err
	}
	if err := model.Create(ctx, &models.EscrowEntry{
		EscrowHoldID: hold.ID, Type: models.EscrowRelease, AmountKobo: hold.AmountKobo, CreatedBy: deal.DeveloperID,
	}); err != nil {
		return err
	}
	if err := moveFromEscrow(ctx, hold, hold.PayeeID, models.WalletRelease); err != nil {
		return err
	}

	return tellSide(ctx, deal, deal.OwnerID, models.NotifyWalletCredited, "The upfront payment for %q is in your wallet.", "/wallet")
}

// turnDownOthers rejects, in one query, what is still open on a property once its deal binds.
func turnDownOthers(ctx context.Context, property models.Property) error {
	now := date.Now(ctx)
	event, err := json.Marshal(models.ProposalEvent{Type: models.ProposalEventRejected, Note: anotherSigned, At: now.UTC()})
	if err != nil {
		return err
	}

	turnedDown, err := db.Table("proposals").
		WhereEq("property_id", property.ID).
		WhereIn("status", models.OpenProposalStatuses).
		Select("id", "developer_id").
		UpdateReturning[[]models.Proposal](ctx, db.Values{
		"status":        models.ProposalRejected,
		"reject_reason": anotherSigned,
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
