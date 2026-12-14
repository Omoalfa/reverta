package admin

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Only lets admins through. Run it after auth.Authenticate, which sends guests to the login page first.
type Only struct{}

func (Only) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user == nil || user.Role != models.Admin {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
