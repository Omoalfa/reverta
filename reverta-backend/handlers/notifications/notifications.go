package notifications

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Index lists the caller's notifications, newest first.
func Index(r *web.Request) *web.Response {
	page, err := model.Query[models.Notification]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page)
}

// Update marks one of the caller's notifications read. Someone else's is a 404.
func Update(r *web.Request) *web.Response {
	notification, err := model.FromRoute[models.Notification](r, "notification")
	if err != nil {
		return web.Fail(err)
	}
	if notification.UserID != models.CurrentUser(r).ID {
		return web.Fail(&db.NotFoundError{})
	}

	if notification.ReadAt == nil {
		if err := model.Update(r, &notification, db.Values{"read_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(notification)
}
