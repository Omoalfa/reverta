package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrAlreadyReported = errors.New("the signed copy is already reported")
	ErrNoCopyReport    = errors.New("the signed copy has no open report")
)

// ReportSignedCopy asks an admin to look at a copy the developer says is wrong. Without it, an owner could lock the developer's
// money by confirming a false one.
func ReportSignedCopy(ctx context.Context, dealID int64, problem string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, agreement, err := lockTalks(ctx, dealID)
		switch {
		case err != nil:
			return err
		case agreement.OwnerSignedAt == nil:
			return ErrOwnerNotSigned
		case agreement.CopyReportedAt != nil:
			return ErrAlreadyReported
		}

		agreement.CopyReportedAt = new(date.Now(ctx))
		agreement.CopyProblem = &problem
		if err := model.Save(ctx, &agreement); err != nil {
			return err
		}
		if err := logCopy(ctx, deal, deal.DeveloperID, models.ActivityCopyReported, map[string]any{"problem": problem}); err != nil {
			return err
		}
		if err := tellAdmins(ctx, models.NotifyCopyReported, fmt.Sprintf("The developer on deal %d says the signed copy is wrong.", deal.ID)); err != nil {
			return err
		}

		return tellSide(ctx, deal, deal.OwnerID, models.NotifyCopyReported,
			"The developer says something is wrong with the signed copy for %q. Reverta is looking into it.", dealLink(deal))
	})
}

// ReviewSignedCopy is an admin's answer to a report. If the copy is wrong, the owner's confirmation is cancelled and they get
// half of holdDays to put it right. After that the developer may take the money back.
func ReviewSignedCopy(ctx context.Context, holdDays int, dealID, adminID int64, isWrong bool, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deal, agreement, err := lockTalks(ctx, dealID)
		if errors.Is(err, ErrTalksOver) || err == nil && agreement.CopyReportedAt == nil {
			return ErrNoCopyReport
		}
		if err != nil {
			return err
		}

		ownerNews := "Reverta checked the signed copy for %q and found nothing wrong with it."
		developerNews := "Reverta checked the signed copy for %q and found nothing wrong with it. You can confirm the signing."
		if isWrong {
			ownerNews = "Reverta cancelled your confirmation for %q because the signed copy is wrong. Replace it and confirm again."
			developerNews = "Reverta agreed that the signed copy for %q is wrong. The owner has to replace it. The deal page shows how long they have."

			// The problem stays, so the owner can see what to put right.
			agreement.OwnerSignedAt, agreement.CopyReportedAt = nil, nil
			if err := restartTimeToSign(ctx, deal, holdDays); err != nil {
				return err
			}
		} else {
			agreement.ClearReport()
		}
		if err := model.Save(ctx, &agreement); err != nil {
			return err
		}
		if err := logCopy(ctx, deal, adminID, models.ActivityCopyReviewed, map[string]any{"wrong": isWrong, "note": note}); err != nil {
			return err
		}

		if err := tellSide(ctx, deal, deal.OwnerID, models.NotifyCopyReviewed, ownerNews, dealLink(deal)); err != nil {
			return err
		}

		return tellSide(ctx, deal, deal.DeveloperID, models.NotifyCopyReviewed, developerNews, dealLink(deal))
	})
}

// restartTimeToSign gives the owner half the normal days, from now, to put a wrong copy right. After that the developer may take
// the money back.
func restartTimeToSign(ctx context.Context, deal models.Deal, holdDays int) error {
	found, err := deal.UpfrontHold(ctx)
	if err != nil || found == nil {
		return err
	}
	hold, err := model.Query[models.EscrowHold]().LockForUpdate().Find(ctx, found.ID)
	if err != nil || hold.Status != models.EscrowHeld {
		return err
	}

	start := date.Now(ctx)
	if hold.DisputedAt != nil {
		// Closing the dispute adds the time since it began, so the half starts there.
		start = *hold.DisputedAt
	}
	hold.HeldUntil = new(start.Add(time.Duration(holdDays) * 24 * time.Hour / 2))

	return model.Save(ctx, &hold)
}

func logCopy(ctx context.Context, deal models.Deal, actorID int64, action string, detail map[string]any) error {
	return model.Create(ctx, &models.ActivityLog{DealID: deal.ID, ActorID: &actorID, Action: action, Detail: db.NewJSON(detail)})
}
