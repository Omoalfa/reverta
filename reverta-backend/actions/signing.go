package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrNotPaid          = errors.New("the upfront payment isn't in escrow yet")
	ErrSignedCopyOnFile = errors.New("a signed copy of the agreement is on file")
	ErrNoSignedCopy     = errors.New("no signed copy of the agreement is on file")
	ErrOwnerSigned      = errors.New("the owner has confirmed the signing")
)

// AddSignedCopy puts a scan or photo of the signed agreement on file. From then on its terms can't change.
func AddSignedCopy(ctx context.Context, dealID int64, file models.File) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, agreement, err := lockForSigning(ctx, dealID)
		if err != nil {
			return err
		}
		if agreement.OwnerSignedAt != nil {
			return ErrOwnerSigned
		}

		deal.Documents.V = append(deal.Documents.V, file)

		return model.Save(ctx, &deal)
	})
}

// RemoveSignedCopy takes a file back off a deal whose signing isn't confirmed yet.
func RemoveSignedCopy(ctx context.Context, dealID int64, key string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, agreement, err := lockTalks(ctx, dealID)
		if err != nil {
			return err
		}
		if agreement.OwnerSignedAt != nil {
			return ErrOwnerSigned
		}

		_, err = model.Query[models.Deal]().WhereEq("id", deal.ID).Update(ctx, db.Values{"documents": models.FileRemoved("documents", key)})

		return err
	})
}

// ConfirmOwnerSigning records the owner's word that everyone signed the printed agreement. It binds nobody yet: that takes the
// developer's confirmation too.
func ConfirmOwnerSigning(ctx context.Context, dealID, version int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, agreement, err := lockForSigning(ctx, dealID)
		switch {
		case err != nil:
			return err
		case agreement.Version != version:
			return ErrAgreementMovedOn
		case len(deal.Documents.V) == 0:
			return ErrNoSignedCopy
		case agreement.OwnerSignedAt != nil:
			return nil
		}

		agreement.OwnerSignedAt = new(date.Now(ctx))
		agreement.ClearReport()

		return saveOwnerSigning(ctx, deal, agreement, models.ActivityOwnerSigned, models.NotifyOwnerSigned,
			"The owner has confirmed the signing of the agreement on %q. Check the signed copy, then confirm it too.")
	})
}

// TakeBackOwnerSigning lets the owner correct a mistake, such as the wrong file, until the developer confirms.
func TakeBackOwnerSigning(ctx context.Context, dealID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, agreement, err := lockTalks(ctx, dealID)
		if err != nil || agreement.OwnerSignedAt == nil {
			return err
		}

		agreement.OwnerSignedAt = nil
		agreement.ClearReport()

		return saveOwnerSigning(ctx, deal, agreement, models.ActivityOwnerUnsigned, models.NotifyOwnerUnsigned,
			"The owner took back their confirmation of the signing on %q. Wait for them to confirm again.")
	})
}

func saveOwnerSigning(ctx context.Context, deal models.Deal, agreement models.Agreement, activity, kind, message string) error {
	if err := model.Save(ctx, &agreement); err != nil {
		return err
	}
	if err := model.Create(ctx, &models.ActivityLog{DealID: deal.ID, ActorID: &deal.OwnerID, Action: activity}); err != nil {
		return err
	}

	return tellSide(ctx, deal, deal.DeveloperID, kind, message, dealLink(deal))
}

// lockForSigning makes sure both sides agree and that any upfront payment is safely in escrow: nobody signs before that.
func lockForSigning(ctx context.Context, dealID int64) (models.Deal, models.Agreement, error) {
	deal, agreement, err := lockTalks(ctx, dealID)
	if err != nil {
		return deal, agreement, err
	}
	if !agreement.IsSettled() {
		return deal, agreement, ErrNotSettled
	}

	proposal, err := model.Find[models.Proposal](ctx, deal.ProposalID)
	if err != nil || proposal.UpfrontPaymentKobo == 0 {
		return deal, agreement, err
	}
	hold, err := deal.UpfrontHold(ctx)
	switch {
	case err != nil:
		return deal, agreement, err
	case hold == nil || hold.Status != models.EscrowHeld:
		return deal, agreement, ErrNotPaid
	case hold.DisputedAt != nil:
		return deal, agreement, ErrMoneyDisputed
	}

	return deal, agreement, nil
}
