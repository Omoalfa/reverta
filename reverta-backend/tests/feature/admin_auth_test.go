package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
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

func TestAdminOverviewCountsWorkWaitingOnAdmins(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	client.CreateMany(2, factories.Property)
	client.Create(factories.Property.State(factories.TitleVerified))
	deal := createDeal(client)
	deal.Status = models.DealActive
	if err := model.Save(client.Context(), &deal); err != nil {
		t.Fatal(err)
	}
	// Nobody has paid this one yet, so it counts for nothing.
	client.Create(factories.EscrowHold.State(factories.UpfrontPaymentFor(deal, 5_000_000*100)))

	client.ActingAs(&admin).Get("/admin").
		AssertOK().
		AssertProp("admin.name", admin.Name).
		AssertProp("stats.awaiting_review", 2).
		AssertProp("stats.live_deals", 1).
		AssertProp("stats.in_escrow_kobo", 0).
		AssertProp("stats.disputes", 0)
}

func TestPagesShareNoAdminWithGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin/login").AssertOK().AssertProp("admin", nil)
}
