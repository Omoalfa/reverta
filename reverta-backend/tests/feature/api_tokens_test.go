package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestIssuedTokenAuthenticatesTheAPI(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.AsDeveloper))

	plain, err := actions.IssueToken(client.Context(), &user, "Safari on iPhone")
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(plain).GetJSON("/api/v1/me").
		AssertOK().
		AssertJSONPath("id", float64(user.ID)).
		AssertJSONPath("role", string(models.Developer))

	stored, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.TokenHash == plain || stored.TokenHash != actions.HashToken(plain) {
		t.Errorf("want only the token's hash stored, got %q", stored.TokenHash)
	}
	if stored.LastUsedAt == nil {
		t.Errorf("want last_used_at set after the request")
	}
}

func TestAPIRejectsMissingAndUnknownTokens(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/me").AssertUnauthorized()
	client.WithToken("rv_not-a-real-token").GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestUnusedTokenExpires(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plain, err := actions.IssueToken(client.Context(), &user, "Chrome on Windows")
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(actions.TokenLifetime + time.Minute)

	client.WithToken(plain).GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestUsingATokenPushesItsExpiryOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plain, err := actions.IssueToken(client.Context(), &user, "Chrome on Windows")
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(20 * 24 * time.Hour)
	client.WithToken(plain).GetJSON("/api/v1/me").AssertOK()

	client.Travel(20 * 24 * time.Hour)
	client.WithToken(plain).GetJSON("/api/v1/me").AssertOK()
}

func TestRevokedTokenStopsWorking(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plain, err := actions.IssueToken(client.Context(), &user, "Firefox on Linux")
	if err != nil {
		t.Fatal(err)
	}
	other, err := actions.IssueToken(client.Context(), &user, "Safari on iPhone")
	if err != nil {
		t.Fatal(err)
	}

	if err := actions.RevokeToken(client.Context(), plain); err != nil {
		t.Fatal(err)
	}

	client.WithToken(plain).GetJSON("/api/v1/me").AssertUnauthorized()
	client.WithToken(other).GetJSON("/api/v1/me").AssertOK()
}
