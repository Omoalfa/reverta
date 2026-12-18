package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// SetUpBuilding covers what concerns every unit: choosing the owner's, and the facilities they share.
func SetUpBuilding(deal *models.Deal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != deal.DeveloperID {
			return auth.Deny("Only the developer sets up the building.")
		}

		return nil
	}
}

func ReviewOwnerUnits(deal *models.Deal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != deal.OwnerID {
			return auth.Deny("Only the property owner answers for their units.")
		}

		return nil
	}
}

// ManageUnit is for whoever lets the unit and collects its rent.
func ManageUnit(unit *models.Unit) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != unit.ManagerID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
