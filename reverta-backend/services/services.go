package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// PortalURL is where landowners and developers sign up and log in: the separate reverta-portal app.
	PortalURL string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		PortalURL: env.String("PORTAL_URL", "http://localhost:5174"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
