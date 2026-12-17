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

// SignAsOwner covers the signed copy and the confirmation that goes with it.
func SignAsOwner(deal *models.Deal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != deal.OwnerID {
			return auth.Deny("Only the property owner uploads and confirms the signed copy.")
		}

		return nil
	}
}

// SignAsDeveloper covers the confirmation that binds the deal, and reporting a wrong signed copy instead.
func SignAsDeveloper(deal *models.Deal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != deal.DeveloperID {
			return auth.Deny("Only the developer answers the owner's signed copy.")
		}

		return nil
	}
}

func WorkOnMilestones(deal *models.Deal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != deal.DeveloperID {
			return auth.Deny("Only the developer submits milestones.")
		}

		return nil
	}
}

func ReviewMilestones(deal *models.Deal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != deal.OwnerID {
			return auth.Deny("Only the property owner approves milestones or sends them back.")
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
