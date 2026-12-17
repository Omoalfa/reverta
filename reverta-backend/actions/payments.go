package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/payments"
)

var (
	ErrNotSettled   = errors.New("the two sides haven't agreed to the same version yet")
	ErrNothingToPay = errors.New("the deal has no upfront payment")
	ErrAlreadyPaid  = errors.New("the upfront payment is already in")
	ErrNoCheckout   = errors.New("the payment provider didn't open a checkout")
)

// PayUpfront opens a checkout for a deal's upfront payment, or gives back the one already open. returnURL is where the developer
// lands afterwards.
func PayUpfront(ctx context.Context, gateways payments.Gateways, holdDays int, deal models.Deal, developer models.User, returnURL string) (models.Payment, error) {
	payment, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Payment, error) {
		hold, err := upfrontHold(ctx, deal.ID)
		if err != nil {
			return models.Payment{}, err
		}

		return pendingPayment(ctx, hold, gateways.Current)
	})
	if err != nil {
		return payment, err
	}

	if payment.CheckoutURL != nil {
		// It may have been paid, or have failed, without our hearing of it.
		if err := ConfirmPayment(ctx, gateways, holdDays, payment.Reference); err != nil {
			return payment, fmt.Errorf("%w: %w", ErrNoCheckout, err)
		}
		payment, err = model.Find[models.Payment](ctx, payment.ID)
		switch {
		case err == nil && payment.Status == models.PaymentPaid:
			return payment, ErrAlreadyPaid
		case err == nil && payment.Status == models.PaymentFailed:
			return PayUpfront(ctx, gateways, holdDays, deal, developer, returnURL)
		}
		return payment, err
	}

	// The provider is called after the transaction, so a slow reply keeps nobody else waiting on the deal.
	url, err := gateways.ByName[payment.Gateway].Checkout(ctx, payments.Order{
		Reference:  payment.Reference,
		AmountKobo: payment.AmountKobo,
		Email:      developer.Email,
		ReturnURL:  returnURL,
	})
	if err != nil {
		return payment, fmt.Errorf("%w: %w", ErrNoCheckout, err)
	}
	payment.CheckoutURL = &url

	return payment, model.Save(ctx, &payment)
}

// upfrontHold finds the hold for a deal's upfront payment, or creates it when the developer first goes to pay.
func upfrontHold(ctx context.Context, dealID int64) (models.EscrowHold, error) {
	none := models.EscrowHold{}
	deal, err := model.Query[models.Deal]().With("agreement", "proposal").LockForUpdate().Find(ctx, dealID)
	switch {
	case err != nil:
		return none, err
	case deal.Status != models.DealAgreement:
		return none, ErrTalksOver
	case deal.Proposal.UpfrontPaymentKobo == 0:
		return none, ErrNothingToPay
	}

	found, err := deal.UpfrontHold(ctx)
	if err != nil {
		return none, err
	}
	if found != nil && found.Status != models.EscrowAwaitingDeposit {
		return none, ErrAlreadyPaid
	}
	if !deal.Agreement.IsSettled() {
		return none, ErrNotSettled
	}
	if !deal.Agreement.CommencementDate.After(date.Today(ctx)) {
		return none, ErrCommencementPassed
	}
	if found != nil {
		return *found, nil
	}

	hold := models.EscrowHold{
		SubjectType: models.SubjectDeal,
		SubjectID:   deal.ID,
		Purpose:     models.PurposeUpfrontPayment,
		PayerID:     deal.DeveloperID,
		PayeeID:     deal.OwnerID,
		AmountKobo:  deal.Proposal.UpfrontPaymentKobo,
	}

	return hold, model.Create(ctx, &hold)
}

// pendingPayment reuses a checkout that is still open, because two open at once could both be paid.
func pendingPayment(ctx context.Context, hold models.EscrowHold, gateway string) (models.Payment, error) {
	open, err := model.Query[models.Payment]().
		WhereEq("escrow_hold_id", hold.ID).
		WhereEq("gateway", gateway).
		WhereEq("status", models.PaymentPending).
		WhereNotNull("checkout_url").
		OrderByDesc("id").
		Limit(1).
		Get(ctx)
	if err != nil {
		return models.Payment{}, err
	}
	if len(open) > 0 {
		return open[0], nil
	}

	payment := models.Payment{
		EscrowHoldID: hold.ID,
		Gateway:      gateway,
		Reference:    "rv-" + strings.ToLower(str.ULID()),
		AmountKobo:   hold.AmountKobo,
	}

	return payment, model.Create(ctx, &payment)
}
