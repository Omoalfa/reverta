package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewDeal is for the two sides of a deal. To anyone else it looks like one that doesn't exist.
func ViewDeal(deal *models.Deal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !deal.IsParty(user.ID) {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func PayUpfront(deal *models.Deal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != deal.DeveloperID {
			return auth.Deny("Only the developer pays the upfront amount.")
		}

		return nil
	}
}
