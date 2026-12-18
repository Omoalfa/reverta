package ownerunitreturns

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/policies"
)

// ReturnForm is what the owner wants instead.
type ReturnForm struct {
	Note string `json:"note"`
}

func (f *ReturnForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReviewOwnerUnits(&deal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReturnForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReturnOwnerUnits(r, deal, form.Note); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
