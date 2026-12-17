package milestonereturns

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

// ReturnForm is what the developer has to put right.
type ReturnForm struct {
	Note string `json:"note"`
}

func (f *ReturnForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	deal, milestone, err := deals.MilestoneFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReviewMilestones(&deal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReturnForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReturnMilestone(r, milestone, form.Note); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
