package changerequests

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/proposals"
	"app/policies"
)

// ChangeRequestForm is the owner's note, and the version of the proposal it's about.
type ChangeRequestForm struct {
	Version int64  `json:"version"`
	Note    string `json:"note"`
}

func (f *ChangeRequestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
		rule.Field(&f.Note, rule.Required, rule.Max(1000)),
	)
}

// Store asks the developer to change their proposal.
func Store(r *web.Request) *web.Response {
	proposal, err := proposals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.AnswerProposal(&proposal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ChangeRequestForm]()
	if err != nil {
		return web.Fail(err)
	}

	proposal, err = actions.RequestProposalChanges(r, proposal, form.Version, form.Note)
	if err != nil {
		return web.Fail(proposals.Conflict(err))
	}

	return web.JSON(proposal)
}
