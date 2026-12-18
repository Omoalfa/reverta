package ownerunitapprovals

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReviewOwnerUnits(&deal)); err != nil {
		return web.Fail(err)
	}

	if err := actions.ApproveOwnerUnits(r, deal); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
