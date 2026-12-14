package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func credentials(email string) url.Values {
	return url.Values{"email": {email}, "password": {"password"}}
}

func TestAdminLogsInToTheDashboard(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))

	client.Get("/admin/login").AssertOK().AssertInertia("Admin/Login")

	client.Post("/admin/login", credentials(admin.Email)).
		AssertRedirect("/admin").
		AssertAuthenticatedAs(&admin)

	client.Get("/admin").
		AssertOK().
		AssertInertia("Admin/Dashboard").
		AssertProp("admin.email", admin.Email)
}

func TestPortalUsersCannotLogInToTheAdmin(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))

	client.From("/admin/login").Post("/admin/login", credentials(developer.Email)).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestAdminLoginRejectsAWrongPassword(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))

	client.From("/admin/login").Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"not-it"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestGuestsAreSentToTheAdminLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin").AssertRedirect("/admin/login")
}

func TestNonAdminSessionsAreForbidden(t *testing.T) {
	client := tests.New(t)
	landowner := client.Create(factories.User)

	client.ActingAs(&landowner).Get("/admin").AssertForbidden()
}

func TestAdminLogsOut(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	client.Post("/admin/login", credentials(admin.Email)).AssertRedirect("/admin")

	client.Post("/admin/logout", nil).AssertRedirect("/admin/login").AssertGuest()

	client.Get("/admin").AssertRedirect("/admin/login")
}
