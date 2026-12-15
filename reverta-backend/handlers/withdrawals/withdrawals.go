package withdrawals

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/proposals"
	"app/models"
	"app/policies"
)

// Store withdraws the developer's own open proposal.
func Store(r *web.Request) *web.Response {
	proposal, err := model.FromRoute[models.Proposal](r, "proposal")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.WithdrawProposal(&proposal)); err != nil {
		return web.Fail(err)
	}

	proposal, err = actions.WithdrawProposal(r, proposal.ID)
	if err != nil {
		return web.Fail(proposals.Conflict(err))
	}

	return web.JSON(proposal)
}
