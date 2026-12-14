package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "demo", Run: demo, WithoutEvents: true},
}

func database(ctx context.Context) error {
	_, err := factories.User.State(factories.AsAdmin).Create(ctx, func(user *models.User) {
		user.Name = "Reverta Admin"
		user.Email = "admin@reverta.test"
	})

	return err
}
