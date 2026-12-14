package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrTitleAlreadyReviewed = errors.New("this title has already been reviewed")

// ReviewTitle records an admin's verdict on a pending title and tells the owner. The row is locked so two
// admins reviewing at once can't both record a verdict.
func ReviewTitle(ctx context.Context, propertyID int64, admin *models.User, verdict models.TitleStatus, note *string) (models.Property, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Property, error) {
		property, err := model.Query[models.Property]().LockForUpdate().Find(ctx, propertyID)
		if err != nil {
			return property, err
		}
		if property.TitleStatus != models.TitlePending {
			return property, ErrTitleAlreadyReviewed
		}

		now := date.Now(ctx)
		property.TitleStatus = verdict
		property.TitleNote = note
		property.TitleReviewedBy = &admin.ID
		property.TitleReviewedAt = &now
		if err := model.Save(ctx, &property); err != nil {
			return property, err
		}

		notification := models.Notification{
			UserID:  property.OwnerID,
			Type:    models.NotifyTitleVerified,
			Message: fmt.Sprintf("The title for %q is verified. Developers can now see your listing.", property.Title),
			Link:    new(fmt.Sprintf("/owner/properties/%d", property.ID)),
		}
		if verdict == models.TitleRejected {
			notification.Type = models.NotifyTitleRejected
			notification.Message = fmt.Sprintf("The title for %q needs attention. See the reviewer's note.", property.Title)
		}

		return property, model.Create(ctx, &notification)
	})
}
