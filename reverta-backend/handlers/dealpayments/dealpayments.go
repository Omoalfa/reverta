package dealpayments

import (
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/models"
	"app/policies"
	"app/services"
)

// Store opens the checkout for the upfront payment. The portal sends the developer to its checkout_url.
func Store(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PayUpfront(&deal)); err != nil {
		return web.Fail(err)
	}

	app := services.From(r)
	payment, err := actions.PayUpfront(r, app.Payments, app.EscrowDays, deal, *models.CurrentUser(r), fmt.Sprintf("%s/deals/%d/payment", app.PortalURL, deal.ID))
	if err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return web.JSON(payment).WithStatus(http.StatusCreated)
}

// Update checks with the provider how the latest payment went. The portal calls it when the developer comes back from
// the checkout, which may be before the webhook.
func Update(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PayUpfront(&deal)); err != nil {
		return web.Fail(err)
	}

	hold, err := deal.UpfrontHold(r)
	if err != nil {
		return web.Fail(err)
	}
	if hold == nil {
		return web.Abort(http.StatusNotFound)
	}
	payment, err := model.Query[models.Payment]().WhereEq("escrow_hold_id", hold.ID).WhereNotNull("checkout_url").OrderByDesc("id").First(r)
	if err != nil {
		return web.Fail(err)
	}

	app := services.From(r)
	if err := actions.ConfirmPayment(r, app.Payments, app.EscrowDays, payment.Reference); err != nil {
		return web.Fail(err)
	}
	payment, err = model.Find[models.Payment](r, payment.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(payment)
}
