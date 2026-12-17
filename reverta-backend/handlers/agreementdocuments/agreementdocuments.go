package agreementdocuments

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/documents"
	"app/handlers/deals"
	"app/models"
)

// Show writes out the agreement as the latest version stands, or as it was signed once the deal binds.
func Show(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	deal, err = model.Query[models.Deal]().With("proposal", "property", "owner", "developer", "agreement").Find(r, deal.ID)
	if err != nil {
		return web.Fail(err)
	}

	if signed := deal.Agreement.SignedText; signed != nil {
		return web.JSON(signed)
	}

	return web.JSON(documents.Agreement(deal))
}
