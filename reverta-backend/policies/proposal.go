package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ListProposals() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.Role != models.Developer {
			return auth.Deny("Only developers have proposals of their own.")
		}

		return nil
	}
}

// CreateProposal lets developers propose on listings open to them. To everyone but the owner, a closed listing
// looks like one that doesn't exist.
func CreateProposal(property *models.Property) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := ViewProperty(property)(ctx, user); err != nil {
			return err
		}
		if user.Role != models.Developer {
			return auth.Deny("Only developers can submit a proposal.")
		}

		return nil
	}
}

func WithdrawProposal(proposal *models.Proposal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != proposal.DeveloperID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
