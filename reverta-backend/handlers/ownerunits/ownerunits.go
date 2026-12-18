package ownerunits

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/models"
	"app/policies"
	"app/services"
)

// AssignForm is the units that go to the owner: exactly as many of each kind as the two sides agreed.
type AssignForm struct {
	UnitIDs []int64 `json:"unit_ids"`

	promised []models.UnitGroup
	units    []models.Unit
}

func (f *AssignForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UnitIDs, rule.Required, rule.Func(f.asAgreed)))
}

func (f *AssignForm) asAgreed(_ context.Context, field validation.Field) error {
	ids, _ := field.Value.([]int64)
	kinds := map[int64]string{}
	for _, unit := range f.units {
		kinds[unit.ID] = models.UnitKind(unit.UnitType)
	}
	chosen := map[string]int64{}
	for _, id := range ids {
		kind, found := kinds[id]
		if !found {
			return field.Fail("Choose units of this building, each of them once.")
		}
		delete(kinds, id)
		chosen[kind]++
	}

	for _, group := range f.promised {
		if chosen[group.Kind()] != group.Count {
			return field.Fail(fmt.Sprintf("The owner gets %d of %q, and you chose %d.", group.Count, group.Type, chosen[group.Kind()]))
		}
		delete(chosen, group.Kind())
	}
	if len(chosen) > 0 {
		return field.Fail("You chose a kind of unit the owner doesn't get.")
	}

	return nil
}

// Update is the developer choosing the owner's units.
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
	proposal, err := model.Find[models.Proposal](r, deal.ProposalID)
	if err != nil {
		return web.Fail(err)
	}
	units, err := model.Query[models.Unit]().WhereEq("deal_id", deal.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	form := AssignForm{promised: proposal.OwnerUnits.V, units: units}
	if len(form.promised) == 0 {
		return web.Fail(deals.Conflict(actions.ErrNoOwnerUnits))
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if err := actions.AssignOwnerUnits(r, services.From(r).MilestoneDays, deal, form.UnitIDs); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
