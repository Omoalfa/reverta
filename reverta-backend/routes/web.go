package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/admindashboard"
	"app/handlers/admindisputes"
	"app/handlers/adminescrow"
	"app/handlers/adminproperties"
	"app/handlers/adminsessions"
	"app/handlers/adminsignedcopies"
	"app/handlers/admintitlereviews"
	"app/handlers/landing"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", landing.Show)

	route.Prefix("/admin").Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", adminsessions.Create).Name("login")
		route.Post("/login", adminsessions.Store).Middleware(middleware.ThrottlePerMinute(10))
	})

	route.Prefix("/admin").Middleware(auth.Authenticate{}, admin.Only{}).Group(func(route *routing.Router) {
		route.Get("", admindashboard.Show).Name("dashboard")
		route.Post("/logout", adminsessions.Destroy)

		route.Get("/properties", adminproperties.Index)
		route.Get("/properties/{property}", adminproperties.Show)
		route.Post("/properties/{property}/title-review", admintitlereviews.Store)

		route.Get("/escrow", adminescrow.Index)
		route.Post("/payments/{payment}/dispute-outcome", admindisputes.Store)
		route.Post("/deals/{deal}/signed-copy-review", adminsignedcopies.Store)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
