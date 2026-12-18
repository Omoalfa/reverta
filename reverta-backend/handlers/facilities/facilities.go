// Package facilities sets what every unit of a building has, so nobody types it unit by unit.
package facilities

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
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

type FacilitiesForm struct {
	Facilities []string `json:"facilities"`
}

func (f *FacilitiesForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Facilities, units.FacilityRules()...))
}

// Update changes the building's facilities, and with them those of every unit that has no list of its own.
func Update(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SetUpBuilding(&deal)); err != nil {
		return web.Fail(err)
	}
	if deal.Status != models.DealLeasing {
		return web.Fail(deals.Conflict(actions.ErrNotLeasing))
	}

	form, err := r.Validate[FacilitiesForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.Property]().WhereEq("id", deal.PropertyID).
		Update(r, db.Values{"unit_facilities": db.NewJSON(units.Tidy(form.Facilities))}); err != nil {
		return web.Fail(err)
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
