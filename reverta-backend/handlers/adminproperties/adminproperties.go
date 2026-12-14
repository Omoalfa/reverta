package adminproperties

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/properties"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	var filters properties.Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query, err := properties.Listings(models.CurrentUser(r), filters)
	if err != nil {
		return web.Fail(err)
	}

	page, err := query.With("owner").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	awaitingReview, err := model.Query[models.Property]().WhereEq("title_status", models.TitlePending).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Properties/Index", inertia.Props{
		"properties":      page.WithQueryString(),
		"filters":         filters,
		"states":          models.NigerianStates,
		"awaiting_review": awaitingReview,
	})
}

// Show is any listing in full, with the title verdict form while its title is pending.
func Show(r *web.Request) *web.Response {
	property, err := model.FromRoute[models.Property](r, "property")
	if err != nil {
		return web.Fail(err)
	}
	owner, err := model.Find[models.User](r, property.OwnerID)
	if err != nil {
		return web.Fail(err)
	}
	view, err := properties.Present(r, property)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Properties/Show", inertia.Props{"property": view, "owner": owner})
}
