package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrMilestoneWaits        = errors.New("an earlier milestone isn't approved yet")
	ErrMilestoneNotPending   = errors.New("the milestone is already submitted or approved")
	ErrMilestoneNotSubmitted = errors.New("the milestone isn't waiting for approval")
	ErrNoEvidence            = errors.New("the milestone has no evidence")
)

// AddEvidence puts a photo or document on the milestone the developer is working on. The owner sees it once it's submitted.
func AddEvidence(ctx context.Context, milestone models.Milestone, file models.File) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, milestone, err := lockCurrentMilestone(ctx, milestone)
		if err != nil {
			return err
		}
		milestone.Evidence.V = append(milestone.Evidence.V, file)

		return model.Save(ctx, &milestone)
	})
}

func RemoveEvidence(ctx context.Context, milestone models.Milestone, key string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, milestone, err := lockCurrentMilestone(ctx, milestone)
		if err != nil {
			return err
		}
		_, err = model.Query[models.Milestone]().WhereEq("id", milestone.ID).Update(ctx, db.Values{"evidence": models.FileRemoved("evidence", key)})

		return err
	})
}

// SubmitMilestone tells the owner that a stage is finished, with the evidence to show for it. They have reviewDays to answer.
func SubmitMilestone(ctx context.Context, reviewDays int, milestone models.Milestone, note *string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, milestone, err := lockCurrentMilestone(ctx, milestone)
		if err != nil {
			return err
		}
		if len(milestone.Evidence.V) == 0 {
			return ErrNoEvidence
		}

		milestone.Status = models.MilestoneSubmitted
		now := date.Now(ctx)
		milestone.SubmittedAt = &now
		milestone.ReviewBy = new(now.AddDate(0, 0, reviewDays))
		milestone.RemindedAt = nil
		milestone.Note = note
		milestone.ReturnNote = nil
		if err := model.Save(ctx, &milestone); err != nil {
			return err
		}
		if err := logMilestone(ctx, milestone, &deal.DeveloperID, models.ActivityMilestoneSubmitted, note); err != nil {
			return err
		}

		return tellOfMilestone(ctx, deal, milestone, deal.OwnerID, models.NotifyMilestoneSubmitted,
			"%s is ready for you to check on %%q. If you don't answer by "+milestone.ReviewBy.Format("2 Jan 2006")+", it counts as approved.")
	})
}

// ReturnMilestone sends a stage back to the developer with what has to be put right.
func ReturnMilestone(ctx context.Context, milestone models.Milestone, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, milestone, err := lockSubmittedMilestone(ctx, milestone)
		if err != nil {
			return err
		}

		milestone.Status = models.MilestonePending
		milestone.SubmittedAt, milestone.ReviewBy = nil, nil
		milestone.ReturnNote = &note
		if err := model.Save(ctx, &milestone); err != nil {
			return err
		}
		if err := logMilestone(ctx, milestone, &deal.OwnerID, models.ActivityMilestoneReturned, &note); err != nil {
			return err
		}

		return tellOfMilestone(ctx, deal, milestone, deal.DeveloperID, models.NotifyMilestoneReturned, "The owner sent back %s on %%q.")
	})
}

// ApproveMilestone is the owner accepting a stage.
func ApproveMilestone(ctx context.Context, milestone models.Milestone) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, milestone, err := lockSubmittedMilestone(ctx, milestone)
		if err != nil {
			return err
		}

		return approve(ctx, deal, milestone, &deal.OwnerID, "The owner approved %s on %%q.")
	})
}

// approve accepts a stage. No money moves. The first approval starts construction, and the last one means the building is ready to
// let, with its units created. actorID is nil when the owner ran out of time, and news is what the developer hears. The caller holds the locks.
func approve(ctx context.Context, deal models.Deal, milestone models.Milestone, actorID *int64, news string) error {
	milestone.Status = models.MilestoneApproved
	milestone.ApprovedAt = new(date.Now(ctx))
	if err := model.Save(ctx, &milestone); err != nil {
		return err
	}
	if err := logMilestone(ctx, milestone, actorID, models.ActivityMilestoneApproved, nil); err != nil {
		return err
	}
	if err := tellOfMilestone(ctx, deal, milestone, deal.DeveloperID, models.NotifyMilestoneApproved, news); err != nil {
		return err
	}

	left, err := model.Query[models.Milestone]().WhereEq("deal_id", deal.ID).Where("status", "<>", models.MilestoneApproved).Count(ctx)
	if err != nil {
		return err
	}
	if left > 0 {
		deal.Status = models.DealConstruction
		return model.Save(ctx, &deal)
	}

	deal.Status = models.DealLeasing
	if err := createUnits(ctx, &deal); err != nil {
		return err
	}
	if err := model.Save(ctx, &deal); err != nil {
		return err
	}
	if _, err := model.Query[models.Property]().WhereEq("id", deal.PropertyID).Update(ctx, db.Values{"status": models.PropertyDeveloped}); err != nil {
		return err
	}
	for _, side := range []int64{deal.OwnerID, deal.DeveloperID} {
		if err := tellSide(ctx, deal, side, models.NotifyBuildingReady, "Every milestone on %q is approved. The building is ready to let.", dealLink(deal)); err != nil {
			return err
		}
	}

	return nil
}

// lockCurrentMilestone locks the one the developer may work on: pending, with every earlier one approved.
func lockCurrentMilestone(ctx context.Context, stale models.Milestone) (models.Deal, models.Milestone, error) {
	deal, milestone, err := lockMilestone(ctx, stale)
	if err != nil {
		return deal, milestone, err
	}
	if milestone.Status != models.MilestonePending {
		return deal, milestone, ErrMilestoneNotPending
	}

	earlier, err := model.Query[models.Milestone]().
		WhereEq("deal_id", deal.ID).
		WhereLt("position", milestone.Position).
		Where("status", "<>", models.MilestoneApproved).
		Count(ctx)
	if err == nil && earlier > 0 {
		err = ErrMilestoneWaits
	}

	return deal, milestone, err
}

func lockSubmittedMilestone(ctx context.Context, stale models.Milestone) (models.Deal, models.Milestone, error) {
	deal, milestone, err := lockMilestone(ctx, stale)
	if err == nil && milestone.Status != models.MilestoneSubmitted {
		err = ErrMilestoneNotSubmitted
	}

	return deal, milestone, err
}

// lockMilestone locks the deal first, the same order as everything else that changes a deal.
func lockMilestone(ctx context.Context, stale models.Milestone) (models.Deal, models.Milestone, error) {
	deal, err := model.Query[models.Deal]().LockForUpdate().Find(ctx, stale.DealID)
	if err != nil {
		return deal, stale, err
	}
	milestone, err := model.Query[models.Milestone]().LockForUpdate().Find(ctx, stale.ID)

	return deal, milestone, err
}

func logMilestone(ctx context.Context, milestone models.Milestone, actorID *int64, action string, note *string) error {
	detail := map[string]any{"milestone_id": milestone.ID, "name": milestone.Name}
	if note != nil {
		detail["note"] = *note
	}
	// The evidence may change after a return, so each submission keeps a record of what it showed.
	if action == models.ActivityMilestoneSubmitted {
		files := make([]string, len(milestone.Evidence.V))
		for i, file := range milestone.Evidence.V {
			files[i] = file.OriginalName
		}
		detail["evidence"] = files
	}

	return model.Create(ctx, &models.ActivityLog{DealID: milestone.DealID, ActorID: actorID, Action: action, Detail: db.NewJSON(detail)})
}

// tellOfMilestone fills in the milestone's name, which its two sides chose, and leaves the place for the property's title.
func tellOfMilestone(ctx context.Context, deal models.Deal, milestone models.Milestone, userID int64, kind, message string) error {
	name := fmt.Sprintf("%q", milestone.Name)

	return tellSide(ctx, deal, userID, kind, fmt.Sprintf(message, strings.ReplaceAll(name, "%", "%%")), dealLink(deal))
}
