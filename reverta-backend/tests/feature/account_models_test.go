package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAPITokenIsFoundByItsHashAndExpires(t *testing.T) {
	client := tests.New(t)
	live := client.Create(factories.APIToken)
	expired := client.Create(factories.APIToken.State(factories.Expired))

	found, err := model.Query[models.APIToken]().With("user").Where("token_hash", "=", live.TokenHash).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if found.ID != live.ID || found.User == nil || found.User.ID != live.UserID {
		t.Errorf("lookup by hash = %+v, want token %d with its user", found, live.ID)
	}
	if found.IsExpired(time.Now()) || !expired.IsExpired(time.Now()) {
		t.Errorf("want the live token valid and the expired one expired")
	}
}

func TestAPITokenHashesAreUnique(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.APIToken)

	second := factories.APIToken.Make(client.Context(), func(tok *models.APIToken) {
		tok.TokenHash = first.TokenHash
	})

	err := model.Create(client.Context(), &second)
	if db.FailureOf(err) != db.UniqueViolation {
		t.Fatalf("duplicate token hash: got %v, want a unique violation", err)
	}
}

func TestUnreadNotificationsForAUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(2, factories.Notification.For("user", user))
	client.Create(factories.Notification.For("user", user).State(factories.Read))
	client.Create(factories.Notification)

	unread, err := model.Query[models.Notification]().
		WhereEq("user_id", user.ID).
		WhereNull("read_at").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if unread != 2 {
		t.Errorf("unread = %d, want 2", unread)
	}
}
