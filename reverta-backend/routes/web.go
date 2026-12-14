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
	"app/handlers/adminsessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Prefix("/admin").Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", adminsessions.Create).Name("login")
		route.Post("/login", adminsessions.Store).Middleware(middleware.ThrottlePerMinute(10))
	})

	route.Prefix("/admin").Middleware(auth.Authenticate{}, admin.Only{}).Group(func(route *routing.Router) {
		route.Get("", admindashboard.Show).Name("dashboard")
		route.Post("/logout", adminsessions.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
