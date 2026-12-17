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

var ErrNoOpenDispute = errors.New("the payment has no open dispute")

// FlagDispute records that a payer asked their bank for the money back, or that the bank has decided. Money still in escrow is
// frozen until an admin closes the dispute: the provider's news doesn't say for certain who kept the money.
func FlagDispute(ctx context.Context, reference string, resolved bool) error {
	payment, err := findPayment(ctx, reference)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, hold, payment, err := lockPayment(ctx, payment)
		if err != nil {
			return err
		}
		if payment.DisputeClosedAt != nil {
			return tellAdmins(ctx, models.NotifyPaymentDisputed, fmt.Sprintf("There's more news on the closed dispute of payment %s. Check it with the provider.", reference))
		}

		now := date.Now(ctx)
		isNew := payment.DisputedAt == nil
		if isNew {
			payment.DisputedAt = &now
		}
		if resolved {
			payment.DisputeResolvedAt = &now
		}
		if err := model.Save(ctx, &payment); err != nil {
			return err
		}

		if isNew {
			if hold.Status == models.EscrowHeld && payment.Status == models.PaymentPaid {
				landed, err := landedIn(ctx, payment)
				if err != nil {
					return err
				}
				if landed.EscrowHoldID != nil {
					hold.DisputedAt = &now
					if err := model.Save(ctx, &hold); err != nil {
						return err
					}
				}
			}
			if err := model.Create(ctx, &models.ActivityLog{DealID: deal.ID, Action: models.ActivityPaymentDisputed}); err != nil {
				return err
			}
		}

		switch {
		case resolved:
			return tellAdmins(ctx, models.NotifyPaymentDisputed, fmt.Sprintf("The bank has decided the dispute on payment %s. Find out who kept the money, then close it.", reference))
		case isNew:
			return tellAdmins(ctx, models.NotifyPaymentDisputed, fmt.Sprintf("Payment %s is disputed with the payer's bank.", reference))
		}
		return nil
	})
}

// CloseDispute ends a dispute the way an admin says the bank decided it. If Reverta kept the money, it unfreezes and the owner gets
// back the days they lost. If not, it leaves the wallet it's in, and a deal still in talks waits for a new payment.
func CloseDispute(ctx context.Context, paymentID, adminID int64, kept bool, note string) error {
	payment, err := model.Find[models.Payment](ctx, paymentID)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, hold, payment, err := lockPayment(ctx, payment)
		if err != nil {
			return err
		}
		if !payment.HasOpenDispute() {
			return ErrNoOpenDispute
		}

		now := date.Now(ctx)
		payment.DisputeClosedAt = &now
		wasPaid := payment.Status == models.PaymentPaid
		if !kept {
			payment.Status = models.PaymentReversed
		}
		if err := model.Save(ctx, &payment); err != nil {
			return err
		}
		if err := model.Create(ctx, &models.ActivityLog{
			DealID: deal.ID, ActorID: &adminID, Action: models.ActivityDisputeClosed,
			Detail: db.NewJSON(map[string]any{"kept": kept, "note": note}),
		}); err != nil {
			return err
		}

		if !wasPaid {
			return nil
		}
		if kept {
			return unfreeze(ctx, deal, hold)
		}

		return reverse(ctx, deal, hold, payment, adminID)
	})
}

func unfreeze(ctx context.Context, deal models.Deal, hold models.EscrowHold) error {
	if hold.DisputedAt == nil {
		return nil
	}

	hold.HeldUntil = new(hold.HeldUntil.Add(date.Now(ctx).Sub(*hold.DisputedAt)))
	hold.DisputedAt = nil
	if err := model.Save(ctx, &hold); err != nil {
		return err
	}

	for _, side := range []int64{deal.OwnerID, deal.DeveloperID} {
		if err := tellSide(ctx, deal, side, models.NotifyDisputeClosed,
			"The bank dispute on the upfront payment for %q is over. Reverta still holds the money, and you can go on to sign.", dealLink(deal)); err != nil {
			return err
		}
	}

	return nil
}

func reverse(ctx context.Context, deal models.Deal, hold models.EscrowHold, payment models.Payment, adminID int64) error {
	landed, err := landedIn(ctx, payment)
	if err != nil {
		return err
	}

	// Money that reached escrow may have moved on since. If it went to the owner, they keep it and the developer owes it: their
	// wallet goes below zero.
	walletID, link := landed.WalletID, "/wallet"
	inEscrow := landed.EscrowHoldID != nil && hold.Status == models.EscrowHeld
	if landed.EscrowHoldID != nil && !inEscrow {
		wallet, err := models.WalletOf(ctx, hold.PayerID)
		if err != nil {
			return err
		}
		walletID = wallet.ID
	}
	if err := model.Create(ctx, &models.WalletEntry{
		WalletID: walletID, Type: models.WalletReversed, AmountKobo: -payment.AmountKobo, EscrowHoldID: &hold.ID,
	}); err != nil {
		return err
	}

	if inEscrow {
		link = dealLink(deal)
		hold.Status = models.EscrowAwaitingDeposit
		hold.HeldUntil, hold.DisputedAt = nil, nil
		if err := model.Save(ctx, &hold); err != nil {
			return err
		}
		if err := model.Create(ctx, &models.EscrowEntry{
			EscrowHoldID: hold.ID, Type: models.EscrowReversal, AmountKobo: payment.AmountKobo, CreatedBy: adminID,
		}); err != nil {
			return err
		}
		if err := tellSide(ctx, deal, deal.OwnerID, models.NotifyPaymentReversed,
			"The developer's bank took back the upfront payment for %q. Don't sign until it's paid again.", link); err != nil {
			return err
		}
	}

	message := "Your bank took back your payment for %q after the dispute, so Reverta no longer has it."
	if landed.EscrowHoldID != nil && hold.Status == models.EscrowReleased {
		message = "Your bank took back your payment for %q, which had already gone to the owner. You now owe that amount to Reverta."
	}

	return tellSide(ctx, deal, deal.DeveloperID, models.NotifyPaymentReversed, message, link)
}

// landedIn finds the entry that first brought a payment into a wallet.
func landedIn(ctx context.Context, payment models.Payment) (models.WalletEntry, error) {
	return model.Query[models.WalletEntry]().WhereEq("payment_id", payment.ID).First(ctx)
}

func lockPayment(ctx context.Context, payment models.Payment) (models.Deal, models.EscrowHold, models.Payment, error) {
	deal, hold, err := lockHold(ctx, payment.EscrowHoldID)
	if err != nil {
		return deal, hold, payment, err
	}
	payment, err = model.Query[models.Payment]().LockForUpdate().Find(ctx, payment.ID)

	return deal, hold, payment, err
}

func tellAdmins(ctx context.Context, kind, message string) error {
	admins, err := model.Query[models.User]().WhereEq("role", models.Admin).Get(ctx)
	if err != nil {
		return err
	}
	for _, admin := range admins {
		if err := model.Create(ctx, &models.Notification{
			UserID: admin.ID, Type: kind, Message: message, Link: new("/admin/escrow"),
		}); err != nil {
			return err
		}
	}

	return nil
}
