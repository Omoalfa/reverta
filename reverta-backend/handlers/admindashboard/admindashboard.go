package admindashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Admin/Dashboard", inertia.Props{"admin": map[string]string{"name": user.Name, "email": user.Email}})
}
