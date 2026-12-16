package acceptances

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/proposals"
	"app/policies"
)

// Store accepts a proposal, which opens talks on the agreement.
func Store(r *web.Request) *web.Response {
	proposal, err := proposals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.AnswerProposal(&proposal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[proposals.VersionForm]()
	if err != nil {
		return web.Fail(err)
	}

	proposal, err = actions.AcceptProposal(r, proposal, form.Version)
	if err != nil {
		return web.Fail(proposals.Conflict(err))
	}

	return web.JSON(proposal)
}
