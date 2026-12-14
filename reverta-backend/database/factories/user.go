package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		Phone:           nigerianPhone(fake),
		Role:            models.Landowner,
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func AsDeveloper(_ *factory.Faker, user *models.User) {
	user.Role = models.Developer
}

func AsAdmin(_ *factory.Faker, user *models.User) {
	user.Role = models.Admin
}

func nigerianPhone(fake *factory.Faker) string {
	prefixes := []string{"803", "806", "813", "703", "805", "807", "809", "817"}

	return fmt.Sprintf("+234%s%07d", pick(fake, prefixes), fake.Number(0, 9_999_999))
}

func pick[T any](fake *factory.Faker, options []T) T {
	return options[fake.Number(0, len(options)-1)]
}
