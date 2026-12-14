package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/me"
	"app/handlers/registrations"
	"app/handlers/tokens"
)

func API(route *routing.Router, cfg *config.Config) {
	guest := route.Prefix("/auth").Middleware(middleware.ThrottlePerMinute(10))
	guest.Post("/register", registrations.Store)
	guest.Post("/login", tokens.Store)

	portal := route.Middleware(auth.Via(apitokens.User))
	portal.Get("/me", me.Show)
	portal.Delete("/auth/session", tokens.Destroy)
}
