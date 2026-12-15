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

// CompareProposals is for the property's owner. Developers never see what others have offered.
func CompareProposals(property *models.Property) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := ViewProperty(property)(ctx, user); err != nil {
			return err
		}
		if !ownsProperty(user, property) {
			return auth.Deny("Only the property's owner can compare its proposals.")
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

// ViewProposal is for the two sides of a proposal. It needs the property loaded.
func ViewProposal(proposal *models.Proposal) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != proposal.DeveloperID && !ownsProperty(user, proposal.Property) {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func ReviseProposal(proposal *models.Proposal) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := ViewProposal(proposal)(ctx, user); err != nil {
			return err
		}
		if user.ID != proposal.DeveloperID {
			return auth.Deny("Only the developer can revise their proposal.")
		}

		return nil
	}
}

// AnswerProposal lets the property's owner respond to a proposal.
func AnswerProposal(proposal *models.Proposal) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := ViewProposal(proposal)(ctx, user); err != nil {
			return err
		}
		if !ownsProperty(user, proposal.Property) {
			return auth.Deny("Only the property's owner can answer a proposal.")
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
