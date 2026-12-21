// Package rentreceipts records rent a manager collected by hand.
package rentreceipts

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/handlers/units"
	"app/models"
	"app/policies"
)

type ReceiptForm struct {
	AmountKobo int64     `json:"amount_kobo"`
	PaidOn     date.Date `json:"paid_on"`
	Method     string    `json:"method"`
	Note       string    `json:"note"`
}

func (f *ReceiptForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountKobo, rule.Required, rule.Min(1)),
		rule.Field(&f.PaidOn, rule.Required, rule.TodayOrBefore),
		rule.Field(&f.Method, rule.Required, rule.In(models.PaidByTransfer, models.PaidInCash, models.PaidByPOS, models.PaidOtherwise)),
		rule.Field(&f.Note, rule.Max(500)),
	)
}

// managed finds the period in the URL for the manager of its unit.
func managed(r *web.Request) (models.RentPayment, models.Unit, error) {
	rent, err := model.FromRoute[models.RentPayment](r, "rent")
	if err != nil {
		return rent, models.Unit{}, err
	}
	tenancy, err := model.Find[models.Tenancy](r, rent.TenancyID)
	if err != nil {
		return rent, models.Unit{}, err
	}
	unit, err := model.Find[models.Unit](r, tenancy.UnitID)
	if err != nil {
		return rent, unit, err
	}

	return rent, unit, auth.Authorize(r, policies.ManageUnit(&unit))
}

// Store records money collected for a period.
func Store(r *web.Request) *web.Response {
	rent, unit, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ReceiptForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordRent(r, rent, models.Receipt{
		AmountKobo: form.AmountKobo, PaidOn: form.PaidOn, Method: form.Method, Note: strings.TrimSpace(form.Note), RecordedBy: models.CurrentUser(r).ID,
	}); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return units.Detail(r, unit.ID, http.StatusCreated)
}

// Destroy takes off a receipt recorded by mistake.
func Destroy(r *web.Request) *web.Response {
	rent, unit, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RemoveReceipt(r, rent, r.PathValue("receipt")); err != nil {
		if errors.Is(err, actions.ErrNoReceipt) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(deals.Conflict(err))
	}

	return units.Detail(r, unit.ID, http.StatusOK)
}
