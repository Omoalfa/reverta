package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type issued struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

func signUp(overrides map[string]any) map[string]any {
	form := map[string]any{
		"name":        "Adaeze Okafor",
		"email":       "Adaeze@Example.com",
		"phone":       "+2348031234567",
		"role":        "developer",
		"password":    "s3cure-pass",
		"device_name": "Safari on iPhone",
	}
	for k, v := range overrides {
		form[k] = v
	}

	return form
}

func TestDeveloperSignsUpAndIsLoggedIn(t *testing.T) {
	client := tests.New(t)

	got := client.PostJSON("/api/v1/auth/register", signUp(nil)).
		AssertCreated().
		AssertJSONPath("user.email", "adaeze@example.com").
		AssertJSONPath("user.role", "developer").
		AssertJSONMissingPath("user.password").
		JSON[issued]()

	client.WithToken(got.Token).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("id", float64(got.User.ID))

	token, err := model.Query[models.APIToken]().WhereEq("user_id", got.User.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token.Name != "Safari on iPhone" {
		t.Errorf("device = %q, want Safari on iPhone", token.Name)
	}
}

func TestNobodySignsUpAsAnAdmin(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/auth/register", signUp(map[string]any{"role": "admin"})).
		AssertUnprocessable().
		AssertInvalid("role")
}

func TestSignUpRejectsATakenEmailAndAWeakPassword(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "adaeze@example.com" })

	client.PostJSON("/api/v1/auth/register", signUp(map[string]any{"password": "short", "phone": "0803"})).
		AssertUnprocessable().
		AssertInvalid("email", "password", "phone")
}

func TestLandownerLogsInWithTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	got := client.PostJSON("/api/v1/auth/login", map[string]any{"email": user.Email, "password": "password"}).
		AssertOK().
		AssertJSONPath("user.id", float64(user.ID)).
		JSON[issued]()

	client.WithToken(got.Token).GetJSON("/api/v1/me").AssertOK()
}

func TestLoginRejectsAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/auth/login", map[string]any{"email": user.Email, "password": "not-it"}).
		AssertUnprocessable().
		AssertInvalidMessage("email", "do not match")
}

func TestAdminsCannotLogInToThePortal(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))

	client.PostJSON("/api/v1/auth/login", map[string]any{"email": admin.Email, "password": "password"}).
		AssertUnprocessable().
		AssertInvalidMessage("email", "do not match")
}

func TestLogoutEndsOnlyThisDevice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	login := map[string]any{"email": user.Email, "password": "password"}
	phone := client.PostJSON("/api/v1/auth/login", login).AssertOK().JSON[issued]().Token
	laptop := client.PostJSON("/api/v1/auth/login", login).AssertOK().JSON[issued]().Token

	client.WithToken(phone).DeleteJSON("/api/v1/auth/session").AssertNoContent()

	client.WithToken(phone).GetJSON("/api/v1/me").AssertUnauthorized()
	client.WithToken(laptop).GetJSON("/api/v1/me").AssertOK()
}

func TestLoginIsThrottled(t *testing.T) {
	client := tests.New(t)
	login := map[string]any{"email": "someone@example.com", "password": "guess"}

	for range 10 {
		client.PostJSON("/api/v1/auth/login", login).AssertUnprocessable()
	}

	client.PostJSON("/api/v1/auth/login", login).AssertTooManyRequests()
}
