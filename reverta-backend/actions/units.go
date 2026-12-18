package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrNotLeasing             = errors.New("construction isn't finished")
	ErrNoOwnerUnits           = errors.New("the deal gives the owner no units")
	ErrOwnerUnitsNotOpen      = errors.New("the owner's units are with the owner, or approved")
	ErrOwnerUnitsNotSubmitted = errors.New("the owner's units aren't waiting for approval")
)

// createUnits gives a finished building the units that were agreed, named "Mini-flat 1", "Mini-flat 2" until someone
// renames them. The developer manages them all until the owner's are settled. The caller saves the deal.
func createUnits(ctx context.Context, deal *models.Deal) error {
	proposal, err := model.Find[models.Proposal](ctx, deal.ProposalID)
	if err != nil {
		return err
	}

	// With nothing for the owner there is nothing to settle, so the units are listed at once.
	var listedAt *time.Time
	if len(proposal.OwnerUnits.V) == 0 {
		listedAt = new(date.Now(ctx))
		deal.OwnerUnitsApprovedAt = listedAt
	}

	units := []models.Unit{}
	for _, group := range proposal.Units.V {
		kind := strings.TrimSpace(group.Type)
		for i := range group.Count {
			units = append(units, models.Unit{
				PropertyID: deal.PropertyID, DealID: &deal.ID, ManagerID: deal.DeveloperID,
				Label: fmt.Sprintf("%s %d", kind, i+1), UnitType: kind, RentCycle: models.RentPerYear, ListedAt: listedAt,
			})
		}
	}

	return model.CreateMany(ctx, units)
}

// AssignOwnerUnits is the developer choosing which units go to the owner. They have reviewDays to answer.
func AssignOwnerUnits(ctx context.Context, reviewDays int, deal models.Deal, unitIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, err := model.Query[models.Deal]().With("proposal").LockForUpdate().Find(ctx, deal.ID)
		if err != nil {
			return err
		}
		switch {
		case deal.Status != models.DealLeasing:
			return ErrNotLeasing
		case len(deal.Proposal.OwnerUnits.V) == 0:
			return ErrNoOwnerUnits
		case deal.OwnerUnitsSubmittedAt != nil:
			return ErrOwnerUnitsNotOpen
		}

		if _, err := model.Query[models.Unit]().WhereEq("deal_id", deal.ID).Update(ctx, db.Values{"for_owner": false}); err != nil {
			return err
		}
		if _, err := model.Query[models.Unit]().WhereEq("deal_id", deal.ID).WhereIn("id", unitIDs).Update(ctx, db.Values{"for_owner": true}); err != nil {
			return err
		}
		now := date.Now(ctx)
		deal.OwnerUnitsSubmittedAt = &now
		deal.OwnerUnitsReviewBy = new(now.AddDate(0, 0, reviewDays))
		deal.OwnerUnitsRemindedAt = nil
		deal.OwnerUnitsReturnNote = nil
		if err := model.Save(ctx, &deal); err != nil {
			return err
		}
		if err := logOwnerUnits(ctx, deal, &deal.DeveloperID, models.ActivityOwnerUnitsAssigned, map[string]any{"unit_ids": unitIDs}); err != nil {
			return err
		}

		return tellSide(ctx, deal, deal.OwnerID, models.NotifyOwnerUnitsAssigned,
			"The developer chose your units in %q. If you don't answer by "+deal.OwnerUnitsReviewBy.Format("2 Jan 2006")+", they count as approved.", dealLink(deal))
	})
}

// ApproveOwnerUnits is the owner accepting the units chosen for them.
func ApproveOwnerUnits(ctx context.Context, deal models.Deal) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, err := lockAssignedUnits(ctx, deal)
		if err != nil {
			return err
		}

		return settleOwnerUnits(ctx, deal, &deal.OwnerID, "The owner accepted their units in %q. Every unit is now listed for rent.")
	})
}

// settleOwnerUnits hands the owner their units to manage and lists the whole building for rent. actorID is nil when the owner
// ran out of time, and news is what the developer hears. The caller holds the lock.
func settleOwnerUnits(ctx context.Context, deal models.Deal, actorID *int64, news string) error {
	now := date.Now(ctx)
	if _, err := model.Query[models.Unit]().WhereEq("deal_id", deal.ID).Update(ctx, db.Values{"listed_at": now}); err != nil {
		return err
	}
	if _, err := model.Query[models.Unit]().WhereEq("deal_id", deal.ID).WhereEq("for_owner", true).Update(ctx, db.Values{"manager_id": deal.OwnerID}); err != nil {
		return err
	}
	deal.OwnerUnitsApprovedAt = &now
	if err := model.Save(ctx, &deal); err != nil {
		return err
	}
	if err := logOwnerUnits(ctx, deal, actorID, models.ActivityOwnerUnitsApproved, map[string]any{}); err != nil {
		return err
	}

	return tellSide(ctx, deal, deal.DeveloperID, models.NotifyOwnerUnitsApproved, news, dealLink(deal))
}

// FinishUnitReviews does for the owner's units what FinishReviews does for milestones: a reminder in the last third of the
// owner's time, and approval when it runs out.
func FinishUnitReviews(ctx context.Context) error {
	now := date.Now(ctx)

	late, err := model.Query[models.Deal]().WhereNull("owner_units_approved_at").WhereLe("owner_units_review_by", now).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	quiet, err := model.Query[models.Deal]().
		WhereNull("owner_units_approved_at").
		WhereNull("owner_units_reminded_at").
		WhereGt("owner_units_review_by", now).
		WhereRaw("owner_units_review_by - (owner_units_review_by - owner_units_submitted_at) / 3 <= ?", now).
		OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	// One that fails doesn't hold up the rest.
	var failed []error
	for _, deal := range late {
		failed = append(failed, settleUnanswered(ctx, deal))
	}
	for _, deal := range quiet {
		failed = append(failed, remindOfUnits(ctx, deal))
	}

	return errors.Join(failed...)
}

func settleUnanswered(ctx context.Context, deal models.Deal) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, err := lockAssignedUnits(ctx, deal)
		// The owner may have answered since we looked, and the developer may even have chosen again.
		if errors.Is(err, ErrOwnerUnitsNotSubmitted) || err == nil && deal.OwnerUnitsReviewBy.After(date.Now(ctx)) {
			return nil
		}
		if err != nil {
			return err
		}

		deal.OwnerUnitsAutoApproved = true
		if err := tellSide(ctx, deal, deal.OwnerID, models.NotifyOwnerUnitsApproved,
			"Your time to answer ran out, so the units chosen for you in %q count as approved. They are yours to manage now.", dealLink(deal)); err != nil {
			return err
		}

		return settleOwnerUnits(ctx, deal, nil, "The owner didn't answer in time, so their units in %q count as approved. Every unit is now listed for rent.")
	})
}

func remindOfUnits(ctx context.Context, deal models.Deal) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, err := lockAssignedUnits(ctx, deal)
		if errors.Is(err, ErrOwnerUnitsNotSubmitted) || err == nil && deal.OwnerUnitsRemindedAt != nil {
			return nil
		}
		if err != nil {
			return err
		}

		deal.OwnerUnitsRemindedAt = new(date.Now(ctx))
		if err := model.Save(ctx, &deal); err != nil {
			return err
		}

		return tellSide(ctx, deal, deal.OwnerID, models.NotifyOwnerUnitsReminder,
			"The units chosen for you in %q still wait for your answer. They count as approved after "+deal.OwnerUnitsReviewBy.Format("2 Jan 2006")+".", dealLink(deal))
	})
}

// ReturnOwnerUnits asks the developer to choose again, with what the owner wants instead.
func ReturnOwnerUnits(ctx context.Context, deal models.Deal, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, err := lockAssignedUnits(ctx, deal)
		if err != nil {
			return err
		}

		deal.OwnerUnitsSubmittedAt, deal.OwnerUnitsReviewBy = nil, nil
		deal.OwnerUnitsReturnNote = &note
		if err := model.Save(ctx, &deal); err != nil {
			return err
		}
		if err := logOwnerUnits(ctx, deal, &deal.OwnerID, models.ActivityOwnerUnitsReturned, map[string]any{"note": note}); err != nil {
			return err
		}

		return tellSide(ctx, deal, deal.DeveloperID, models.NotifyOwnerUnitsReturned, "The owner asked for different units in %q.", dealLink(deal))
	})
}

func lockAssignedUnits(ctx context.Context, stale models.Deal) (models.Deal, error) {
	deal, err := model.Query[models.Deal]().LockForUpdate().Find(ctx, stale.ID)
	if err == nil && (deal.OwnerUnitsSubmittedAt == nil || deal.OwnerUnitsApprovedAt != nil) {
		err = ErrOwnerUnitsNotSubmitted
	}

	return deal, err
}

func logOwnerUnits(ctx context.Context, deal models.Deal, actorID *int64, action string, detail map[string]any) error {
	return model.Create(ctx, &models.ActivityLog{DealID: deal.ID, ActorID: actorID, Action: action, Detail: db.NewJSON(detail)})
}
