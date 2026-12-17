package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrMoneyHeld     = errors.New("the owner still has time to sign for the money in escrow")
	ErrMoneyDisputed = errors.New("the escrow is frozen by a dispute")
)

// refundEscrow sends a deal's held money back to the developer's wallet, when its talks end. The owner may end them any time.
// The developer has to give the owner until the deadline to sign, and can't once they have. The caller holds the lock on the deal.
func refundEscrow(ctx context.Context, deal models.Deal, actorID int64) error {
	found, err := deal.UpfrontHold(ctx)
	if err != nil || found == nil {
		return err
	}
	hold, err := model.Query[models.EscrowHold]().LockForUpdate().Find(ctx, found.ID)
	if err != nil {
		return err
	}

	switch {
	case hold.Status != models.EscrowHeld:
		return nil
	case hold.DisputedAt != nil:
		return ErrMoneyDisputed
	case actorID == deal.DeveloperID && date.Now(ctx).Before(*hold.HeldUntil):
		return ErrMoneyHeld
	}

	if actorID == deal.DeveloperID {
		agreement, err := model.Query[models.Agreement]().WhereEq("deal_id", deal.ID).First(ctx)
		if err != nil {
			return err
		}
		if agreement.OwnerSignedAt != nil {
			return ErrOwnerSigned
		}
	}

	hold.Status = models.EscrowRefunded
	if err := model.Save(ctx, &hold); err != nil {
		return err
	}
	if err := model.Create(ctx, &models.EscrowEntry{
		EscrowHoldID: hold.ID, Type: models.EscrowRefund, AmountKobo: hold.AmountKobo, CreatedBy: actorID,
	}); err != nil {
		return err
	}

	if err := moveFromEscrow(ctx, hold, hold.PayerID, models.WalletRefund); err != nil {
		return err
	}

	return tellOfWallet(ctx, deal, "Your upfront payment for %q is back in your wallet.")
}

// moveFromEscrow takes a hold's money out of Reverta's escrow wallet and into a user's.
func moveFromEscrow(ctx context.Context, hold models.EscrowHold, userID int64, reason models.WalletEntryType) error {
	escrow, err := models.RevertaWallet(ctx, models.EscrowWallet)
	if err != nil {
		return err
	}
	wallet, err := models.WalletOf(ctx, userID)
	if err != nil {
		return err
	}
	for _, entry := range []models.WalletEntry{
		{WalletID: escrow.ID, Type: reason, AmountKobo: -hold.AmountKobo, EscrowHoldID: &hold.ID},
		{WalletID: wallet.ID, Type: reason, AmountKobo: hold.AmountKobo, EscrowHoldID: &hold.ID},
	} {
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
	}

	return nil
}

// tellOfWallet tells the developer about money that came to their wallet from a deal.
func tellOfWallet(ctx context.Context, deal models.Deal, message string) error {
	return tellSide(ctx, deal, deal.DeveloperID, models.NotifyWalletCredited, message, "/wallet")
}
