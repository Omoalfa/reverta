package deals

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/properties"
	"app/handlers/units"
	"app/models"
	"app/policies"
	"app/services"
)

// Side is one side of the deal. Its contact details stay private until the deal binds both.
type Side struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone,omitempty"`
	Email string `json:"email,omitempty"`
}

func sideOf(deal models.Deal, user models.User) Side {
	side := Side{ID: user.ID, Name: user.Name}
	if deal.IsBinding() {
		side.Phone, side.Email = user.Phone, user.Email
	}

	return side
}

// MilestoneView is a milestone with links to its evidence.
type MilestoneView struct {
	models.Milestone
	Evidence []properties.FileLink `json:"evidence"`
}

type DealView struct {
	models.Deal
	Property  properties.PropertyView `json:"property"`
	Owner     Side                    `json:"owner"`
	Developer Side                    `json:"developer"`
	// Escrow is the upfront payment, from when the developer first goes to pay.
	Escrow *models.EscrowHold `json:"escrow"`
	// Documents are the files of the signed agreement.
	Documents []properties.FileLink `json:"documents"`
	// Milestones are the stages of the build, in order. Empty until the deal binds.
	Milestones []MilestoneView `json:"milestones"`
	// Units are those of the building, created when construction ends.
	Units []units.UnitView `json:"units"`
	// EscrowDays is how long the owner will have to sign once the payment is in.
	EscrowDays int `json:"escrow_days"`
	// MilestoneDays is how long the owner has to answer each submitted milestone, and the units chosen for them.
	MilestoneDays int `json:"milestone_days"`
}

// Show gives a deal to its two sides, with the terms they accepted and the agreement they are settling.
func Show(r *web.Request) *web.Response {
	deal, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return Respond(r, deal.ID, http.StatusOK)
}

// Respond answers with the deal as it now stands.
func Respond(r *web.Request, dealID int64, status int) *web.Response {
	deal, err := model.Query[models.Deal]().With("proposal", "property", "owner", "developer", "agreement").Find(r, dealID)
	if err != nil {
		return web.Fail(err)
	}
	property, err := properties.Present(r, *deal.Property)
	if err != nil {
		return web.Fail(err)
	}

	documents, err := properties.DocumentLinks(r, deal.Documents.V)
	if err != nil {
		return web.Fail(err)
	}
	hold, err := deal.UpfrontHold(r)
	if err != nil {
		return web.Fail(err)
	}

	milestones, err := milestonesOf(r, deal)
	if err != nil {
		return web.Fail(err)
	}

	unitViews, err := unitsOf(r, deal)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(DealView{
		Units:         unitViews,
		Milestones:    milestones,
		Documents:     documents,
		Escrow:        hold,
		EscrowDays:    services.From(r).EscrowDays,
		MilestoneDays: services.From(r).MilestoneDays,
		Deal:          deal,
		Property:      property,
		Owner:         sideOf(deal, *deal.Owner),
		Developer:     sideOf(deal, *deal.Developer),
	}).WithStatus(status)
}

func milestonesOf(r *web.Request, deal models.Deal) ([]MilestoneView, error) {
	milestones, err := model.Query[models.Milestone]().WhereEq("deal_id", deal.ID).OrderBy("position").Get(r)
	views := make([]MilestoneView, len(milestones))
	for i, milestone := range milestones {
		// What the developer is still preparing isn't for the owner yet.
		if milestone.Status == models.MilestonePending && models.CurrentUser(r).ID != deal.DeveloperID {
			milestone.Evidence.V, milestone.Note = nil, nil
		}
		evidence, err := properties.DocumentLinks(r, milestone.Evidence.V)
		if err != nil {
			return nil, err
		}
		views[i] = MilestoneView{Milestone: milestone, Evidence: evidence}
	}

	return views, err
}

func unitsOf(r *web.Request, deal models.Deal) ([]units.UnitView, error) {
	found, err := model.Query[models.Unit]().WhereEq("deal_id", deal.ID).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(found))
	for i, unit := range found {
		ids[i] = unit.ID
	}
	tenants, err := units.Occupancies(r, ids)
	if err != nil {
		return nil, err
	}

	views := make([]units.UnitView, len(found))
	for i, unit := range found {
		if views[i], err = units.Present(r, *deal.Property, unit); err != nil {
			return nil, err
		}
		views[i].Tenant = tenants[unit.ID]
	}

	return views, nil
}

// MilestoneFromRoute finds the milestone in the URL, and its deal, for one of the deal's two sides. Anyone else gets a 404.
func MilestoneFromRoute(r *web.Request) (models.Deal, models.Milestone, error) {
	milestone, err := model.FromRoute[models.Milestone](r, "milestone")
	if err != nil {
		return models.Deal{}, milestone, err
	}
	deal, err := model.Find[models.Deal](r, milestone.DealID)
	if err != nil {
		return deal, milestone, err
	}

	return deal, milestone, auth.Authorize(r, policies.ViewDeal(&deal))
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
		actions.ErrTalksOver:              "The talks on this agreement are over.",
		actions.ErrAgreementMovedOn:       "The agreement has changed since you opened it. Review the latest version first.",
		actions.ErrAgreementUnchanged:     "Change something before sending a new version.",
		actions.ErrNoCommencementDate:     "Choose a commencement date before you agree.",
		actions.ErrCommencementPassed:     "The commencement date has to be after today. Choose a later one.",
		actions.ErrNotSettled:             "You both have to agree to the latest version before the payment.",
		actions.ErrNothingToPay:           "This deal has no upfront payment.",
		actions.ErrAlreadyPaid:            "The upfront payment is already in.",
		actions.ErrMoneyHeld:              "Your payment is in escrow. You can end the talks on your own once the owner's time to sign runs out.",
		actions.ErrNotPaid:                "The upfront payment has to be in escrow before anyone signs.",
		actions.ErrSignedCopyOnFile:       "A signed copy is on file, so the terms can't change. The owner has to remove it first.",
		actions.ErrNoSignedCopy:           "Upload the signed agreement before you confirm it.",
		actions.ErrOwnerNotSigned:         "The owner hasn't confirmed the signing yet.",
		actions.ErrWrongRelease:           "That isn't the amount in escrow. Nothing was released.",
		actions.ErrAlreadyReported:        "Reverta is already looking into this copy.",
		actions.ErrOwnerSigned:            "The owner has already confirmed the signing.",
		actions.ErrMilestoneWaits:         "The milestone before this one has to be approved first.",
		actions.ErrMilestoneNotPending:    "This milestone is already with the owner, or approved.",
		actions.ErrMilestoneNotSubmitted:  "This milestone isn't waiting for your answer any more.",
		actions.ErrNoEvidence:             "Add at least one photo or document before you submit.",
		actions.ErrNotLeasing:             "The building has to be finished first.",
		actions.ErrNoOwnerUnits:           "This deal gives the owner no units.",
		actions.ErrOwnerUnitsNotOpen:      "The owner's units are already with the owner, or approved.",
		actions.ErrOwnerUnitsNotSubmitted: "The units aren't waiting for your answer any more.",
		actions.ErrNotListed:              "The unit has to be listed first. That happens once the owner's units are settled.",
		actions.ErrTenancyOverlap:         "Someone else rents this unit for part of that time. Check the dates.",
		actions.ErrRentAfterEnd:           "Rent was recorded for time after that date. Take those receipts off first, or choose a later date.",
		actions.ErrOverpaid:               "That's more than is still due for this period.",
		actions.ErrReceiptSettled:         "A receipt can only be taken off within a day of recording it.",
		actions.ErrMoneyDisputed:          "The payment is disputed with the bank, so its money is frozen. Contact Reverta.",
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
