package deals

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/properties"
	"app/models"
	"app/policies"
	"app/services"
)

// PersonName is a side of the deal by name only: contact details stay private until the deal binds both.
type PersonName struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type DealView struct {
	models.Deal
	Property  properties.PropertyView `json:"property"`
	Owner     PersonName              `json:"owner"`
	Developer PersonName              `json:"developer"`
	// Escrow is the upfront payment, from when the developer first goes to pay.
	Escrow *models.EscrowHold `json:"escrow"`
	// EscrowDays is how long the owner will have to sign once the payment is in.
	EscrowDays int `json:"escrow_days"`
}

// Show gives a deal to its two sides, with the terms they accepted and the agreement they are settling.
func Show(r *web.Request) *web.Response {
	deal, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	deal, err = model.Query[models.Deal]().With("proposal", "property", "owner", "developer", "agreement").Find(r, deal.ID)
	if err != nil {
		return web.Fail(err)
	}
	property, err := properties.Present(r, *deal.Property)
	if err != nil {
		return web.Fail(err)
	}

	hold, err := deal.UpfrontHold(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(DealView{
		Escrow:     hold,
		EscrowDays: services.From(r).EscrowDays,
		Deal:       deal,
		Property:   property,
		Owner:      PersonName{ID: deal.Owner.ID, Name: deal.Owner.Name},
		Developer:  PersonName{ID: deal.Developer.ID, Name: deal.Developer.Name},
	})
}

// FromRoute finds the deal in the URL for one of its two sides. Anyone else gets a 404.
func FromRoute(r *web.Request) (models.Deal, error) {
	deal, err := model.FromRoute[models.Deal](r, "deal")
	if err != nil {
		return deal, err
	}

	return deal, auth.Authorize(r, policies.ViewDeal(&deal))
}

// Conflict turns an action's refusal into a 409 that says what to do. Other errors pass through.
func Conflict(err error) error {
	for refusal, message := range map[error]string{
		actions.ErrTalksOver:          "The talks on this agreement are over.",
		actions.ErrAgreementMovedOn:   "The agreement has changed since you opened it. Review the latest version first.",
		actions.ErrAgreementUnchanged: "Change something before sending a new version.",
		actions.ErrNoCommencementDate: "Choose a commencement date before you agree.",
		actions.ErrCommencementPassed: "The commencement date has to be after today. Choose a later one.",
		actions.ErrNotSettled:         "You both have to agree to the latest version before the payment.",
		actions.ErrNothingToPay:       "This deal has no upfront payment.",
		actions.ErrAlreadyPaid:        "The upfront payment is already in.",
		actions.ErrMoneyHeld:          "Your payment is in escrow. You can end the talks on your own once the owner's time to sign runs out.",
		actions.ErrMoneyDisputed:      "The payment is disputed with the bank, so its money is frozen. Contact Reverta.",
	} {
		if errors.Is(err, refusal) {
			return web.Errorf(http.StatusConflict, "%s", message)
		}
	}

	if errors.Is(err, actions.ErrNoCheckout) {
		return &web.Error{Status: http.StatusBadGateway, Message: "The payment page didn't open. Nothing was charged. Try again in a moment.", Err: err}
	}

	return err
}
