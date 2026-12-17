package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// FinishReviews keeps a quiet owner from stopping the build. It reminds them in the last third of their time to answer, and
// approves what they still haven't answered when it runs out. The scheduler runs it, and it's safe to repeat.
func FinishReviews(ctx context.Context) error {
	now := date.Now(ctx)

	late, err := model.Query[models.Milestone]().WhereEq("status", models.MilestoneSubmitted).WhereLe("review_by", now).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	quiet, err := model.Query[models.Milestone]().
		WhereEq("status", models.MilestoneSubmitted).
		WhereNull("reminded_at").
		WhereGt("review_by", now).
		WhereRaw("review_by - (review_by - submitted_at) / 3 <= ?", now).
		OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	// One that fails doesn't hold up the rest.
	var failed []error
	for _, milestone := range late {
		failed = append(failed, approveUnanswered(ctx, milestone))
	}
	for _, milestone := range quiet {
		failed = append(failed, remindOwner(ctx, milestone))
	}

	return errors.Join(failed...)
}

func approveUnanswered(ctx context.Context, milestone models.Milestone) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, milestone, err := lockSubmittedMilestone(ctx, milestone)
		// The owner may have answered since we looked, and the developer may even have submitted again.
		if errors.Is(err, ErrMilestoneNotSubmitted) || err == nil && milestone.ReviewBy.After(date.Now(ctx)) {
			return nil
		}
		if err != nil {
			return err
		}

		milestone.AutoApproved = true
		if err := tellOfMilestone(ctx, deal, milestone, deal.OwnerID, models.NotifyMilestoneApproved,
			"Your time to answer ran out, so %s on %%q counts as approved."); err != nil {
			return err
		}

		return approve(ctx, deal, milestone, nil, "The owner didn't answer in time, so %s on %%q counts as approved.")
	})
}

func remindOwner(ctx context.Context, milestone models.Milestone) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, milestone, err := lockSubmittedMilestone(ctx, milestone)
		if errors.Is(err, ErrMilestoneNotSubmitted) || err == nil && milestone.RemindedAt != nil {
			return nil
		}
		if err != nil {
			return err
		}

		milestone.RemindedAt = new(date.Now(ctx))
		if err := model.Save(ctx, &milestone); err != nil {
			return err
		}

		return tellOfMilestone(ctx, deal, milestone, deal.OwnerID, models.NotifyMilestoneReminder,
			"%s on %%q still waits for your answer. It counts as approved after "+milestone.ReviewBy.Format("2 Jan 2006")+".")
	})
}
