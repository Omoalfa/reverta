package milestonesubmissions

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/policies"
	"app/services"
)

// SubmissionForm is what the developer wants the owner to know, if anything. The evidence is uploaded before.
type SubmissionForm struct {
	Note *string `json:"note"`
}

func (f *SubmissionForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	deal, milestone, err := deals.MilestoneFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.WorkOnMilestones(&deal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SubmissionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SubmitMilestone(r, services.From(r).MilestoneDays, milestone, form.Note); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
