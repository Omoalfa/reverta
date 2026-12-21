package services

import (
	"context"
	"errors"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/payments"
)

type Services struct {
	// PortalURL is where landowners and developers sign up and log in: the separate reverta-portal app.
	PortalURL string
	Payments  payments.Gateways
	// EscrowDays is how long the owner has to sign once the upfront payment is in. After that the developer may take it back.
	EscrowDays int
	// MilestoneDays is how long the owner has to answer a submitted milestone, or the units chosen for them, before it counts as approved.
	MilestoneDays int
	// RentGraceDays is how long after rent falls due it counts as overdue.
	RentGraceDays int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		PortalURL:     env.String("PORTAL_URL", "http://localhost:5174"),
		Payments:      payments.FromEnv(env),
		EscrowDays:    env.Value("ESCROW_DAYS", 14, wholeDays),
		MilestoneDays: env.Value("MILESTONE_DAYS", 7, wholeDays),
		RentGraceDays: env.Value("RENT_GRACE_DAYS", 5, wholeDays),
	}
}

func wholeDays(value string) (int, error) {
	days, err := strconv.Atoi(value)
	if err != nil || days < 1 {
		return 0, errors.New("isn't a whole number of days, at least 1")
	}

	return days, nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
