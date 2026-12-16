package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func CreateProperty() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.Role != models.Landowner {
			return auth.Deny("Only property owners can list a property.")
		}

		return nil
	}
}

// ViewProperty lets the owner see their listing, and developers see it once its title is verified. Everyone
// else gets a 404, so the API doesn't reveal which listings exist.
func ViewProperty(property *models.Property) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if ownsProperty(user, property) || user.Role == models.Developer && property.IsOpenToDevelopers() {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

func UpdateProperty(property *models.Property) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !ownsProperty(user, property) {
			return auth.DenyAsNotFound()
		}
		if property.IsLocked() {
			return auth.Deny("This listing is in talks or in a deal, so it can't be edited.")
		}

		return nil
	}
}

func ownsProperty(user *models.User, property *models.Property) bool {
	return user.ID == property.OwnerID
}
