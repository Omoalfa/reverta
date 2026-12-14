package notificationcounts

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show is the unread count behind the bell. The portal polls it, so it reads one indexed count and nothing else.
func Show(r *web.Request) *web.Response {
	unread, err := unreadFor(r).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"unread": unread})
}

// Destroy marks every unread notification read: "mark all as read".
func Destroy(r *web.Request) *web.Response {
	if _, err := unreadFor(r).Update(r, map[string]any{"read_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func unreadFor(r *web.Request) *model.Builder[models.Notification] {
	return model.Query[models.Notification]().WhereEq("user_id", models.CurrentUser(r).ID).WhereNull("read_at")
}
