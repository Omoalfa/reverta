package signedcopies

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

// Store adds one file: the whole signed agreement, or a photo of one of its pages.
func Store(r *web.Request) *web.Response {
	deal, err := ownersDeal(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := uploads.Keep(r, models.SignedAgreement, func(file models.File) error {
		return actions.AddSignedCopy(r, deal.ID, file)
	}); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	deal, err := ownersDeal(r)
	if err != nil {
		return web.Fail(err)
	}

	document, ok := models.FindFile(deal.Documents.V, r.PathValue("document"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.RemoveSignedCopy(r, deal.ID, document.Key); err != nil {
		return web.Fail(deals.Conflict(err))
	}
	if err := storage.Use("local").Delete(r, document.Path()); err != nil {
		return web.Fail(err)
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}

func ownersDeal(r *web.Request) (models.Deal, error) {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return deal, err
	}

	return deal, auth.Authorize(r, policies.SignAsOwner(&deal))
}
