package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/payments"
)

// ErrUnknownPayment is news about a payment we never asked for.
var ErrUnknownPayment = errors.New("no payment has this reference")

// ConfirmPayment asks the provider about a payment and records what it says. It's safe to repeat: the webhook and the
// developer's return from the checkout both call it, in any order. The money is held for holdDays.
func ConfirmPayment(ctx context.Context, gateways payments.Gateways, holdDays int, reference string) error {
	payment, err := findPayment(ctx, reference)
	if err != nil || payment.IsFinal() {
		return err
	}
	gateway := gateways.ByName[payment.Gateway]
	if gateway == nil {
		return fmt.Errorf("payment %s started with %s, which isn't set up here", reference, payment.Gateway)
	}

	receipt, err := gateway.Check(ctx, payments.Order{Reference: payment.Reference, AmountKobo: payment.AmountKobo})
	if err != nil {
		return err
	}

	switch receipt.Status {
	case payments.Paid:
		if receipt.AmountKobo != payment.AmountKobo {
			return fmt.Errorf("payment %s brought %d kobo, not the %d we asked for", reference, receipt.AmountKobo, payment.AmountKobo)
		}
		return recordDeposit(ctx, payment, holdDays)
	case payments.Failed:
		// Only a pending one, in case its success was recorded since we read it.
		_, err = model.Query[models.Payment]().WhereEq("id", payment.ID).WhereEq("status", models.PaymentPending).
			Update(ctx, db.Values{"status": models.PaymentFailed})
	}

	return err
}

func recordDeposit(ctx context.Context, payment models.Payment, holdDays int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, hold, err := lockHold(ctx, payment.EscrowHoldID)
		if err != nil {
			return err
		}
		payment, err := model.Query[models.Payment]().LockForUpdate().Find(ctx, payment.ID)
		if err != nil || payment.IsFinal() {
			return err
		}

		now := date.Now(ctx)
		payment.Status = models.PaymentPaid
		payment.PaidAt = &now
		if err := model.Save(ctx, &payment); err != nil {
			return err
		}

		// The talks ended while the checkout was open, or another payment came first.
		if deal.Status != models.DealAgreement || hold.Status != models.EscrowAwaitingDeposit {
			wallet, err := models.WalletOf(ctx, hold.PayerID)
			if err != nil {
				return err
			}
			if err := model.Create(ctx, &models.WalletEntry{
				WalletID: wallet.ID, Type: models.WalletUnused, AmountKobo: payment.AmountKobo, PaymentID: &payment.ID,
			}); err != nil {
				return err
			}

			return tellOfWallet(ctx, deal, "A payment for %q arrived when it was no longer needed. It's in your wallet.")
		}

		hold.Status = models.EscrowHeld
		hold.HeldUntil = new(now.AddDate(0, 0, holdDays))
		if err := model.Save(ctx, &hold); err != nil {
			return err
		}
		if err := model.Create(ctx, &models.EscrowEntry{
			EscrowHoldID: hold.ID, Type: models.EscrowDeposit, AmountKobo: payment.AmountKobo, CreatedBy: hold.PayerID,
		}); err != nil {
			return err
		}
		escrow, err := models.RevertaWallet(ctx, models.EscrowWallet)
		if err != nil {
			return err
		}
		if err := model.Create(ctx, &models.WalletEntry{
			WalletID: escrow.ID, Type: models.WalletDeposit, AmountKobo: payment.AmountKobo, PaymentID: &payment.ID, EscrowHoldID: &hold.ID,
		}); err != nil {
			return err
		}
		if err := model.Create(ctx, &models.ActivityLog{DealID: deal.ID, ActorID: &hold.PayerID, Action: models.ActivityUpfrontPaid}); err != nil {
			return err
		}

		if err := tellSide(ctx, deal, deal.DeveloperID, models.NotifyUpfrontPaid,
			"Your upfront payment for %q arrived. Reverta is holding it until you both confirm the signing.", dealLink(deal)); err != nil {
			return err
		}

		return tellSide(ctx, deal, deal.OwnerID, models.NotifyUpfrontPaid,
			"The developer has paid the upfront amount for %q. Reverta is holding it. You can sign the agreement now.", dealLink(deal))
	})
}

func findPayment(ctx context.Context, reference string) (models.Payment, error) {
	payment, err := model.Query[models.Payment]().WhereEq("reference", reference).First(ctx)
	if db.IsNotFound(err) {
		err = ErrUnknownPayment
	}

	return payment, err
}

// lockHold locks a hold's deal first, the same order as everything else that changes a deal.
func lockHold(ctx context.Context, id int64) (models.Deal, models.EscrowHold, error) {
	hold, err := model.Find[models.EscrowHold](ctx, id)
	if err != nil {
		return models.Deal{}, hold, err
	}
	deal, err := model.Query[models.Deal]().LockForUpdate().Find(ctx, hold.SubjectID)
	if err != nil {
		return deal, hold, err
	}
	hold, err = model.Query[models.EscrowHold]().LockForUpdate().Find(ctx, id)

	return deal, hold, err
}
