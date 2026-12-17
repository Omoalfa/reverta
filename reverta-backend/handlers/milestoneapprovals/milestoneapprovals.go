package milestoneapprovals

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	deal, milestone, err := deals.MilestoneFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReviewMilestones(&deal)); err != nil {
		return web.Fail(err)
	}

	if err := actions.ApproveMilestone(r, milestone); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
