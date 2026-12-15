package withdrawals

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

// Store withdraws the developer's own pending proposal.
func Store(r *web.Request) *web.Response {
	proposal, err := model.FromRoute[models.Proposal](r, "proposal")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.WithdrawProposal(&proposal)); err != nil {
		return web.Fail(err)
	}

	proposal, err = actions.WithdrawProposal(r, proposal.ID)
	if errors.Is(err, actions.ErrProposalAnswered) {
		return web.Fail(web.Errorf(http.StatusConflict, "This proposal is no longer pending, so it can't be withdrawn."))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(proposal)
}
