package landing

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Landing", inertia.Props{"portalUrl": services.From(r).PortalURL})
}
