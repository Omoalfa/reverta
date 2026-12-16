package agreementdocuments

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/documents"
	"app/handlers/deals"
	"app/models"
)

// Show writes out the agreement as the latest version stands.
func Show(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	deal, err = model.Query[models.Deal]().With("proposal", "property", "owner", "developer", "agreement").Find(r, deal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(documents.Agreement(deal))
}
