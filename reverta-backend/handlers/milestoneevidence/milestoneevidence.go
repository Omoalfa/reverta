package milestoneevidence

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/handlers/uploads"
	"app/models"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	deal, milestone, err := deals.MilestoneFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.WorkOnMilestones(&deal)); err != nil {
		return web.Fail(err)
	}

	if err := uploads.Keep(r, "", func(file models.File) error {
		return actions.AddEvidence(r, milestone, file)
	}); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	deal, milestone, err := deals.MilestoneFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.WorkOnMilestones(&deal)); err != nil {
		return web.Fail(err)
	}

	file, ok := models.FindFile(milestone.Evidence.V, r.PathValue("file"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.RemoveEvidence(r, milestone, file.Key); err != nil {
		return web.Fail(deals.Conflict(err))
	}
	if err := storage.Use("local").Delete(r, file.Path()); err != nil {
		return web.Fail(err)
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
