package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersSeeTheirOwnNotificationsNewestFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Notification.For("user", user), func(n *models.Notification) { n.Message = "First" })
	client.Create(factories.Notification.For("user", user), func(n *models.Notification) { n.Message = "Second" })
	client.Create(factories.Notification)

	client.ActingAs(&user).GetJSON("/api/v1/notifications").
		AssertOK().
		AssertJSONPath("total", float64(2)).
		AssertJSONPath("data.0.message", "Second")
}

func TestTheBellCountsUnreadNotifications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(2, factories.Notification.For("user", user))
	client.Create(factories.Notification.For("user", user).State(factories.Read))

	client.ActingAs(&user).GetJSON("/api/v1/notifications/unread").AssertOK().AssertJSONPath("unread", float64(2))
}

func TestOpeningANotificationMarksItRead(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	notification := client.Create(factories.Notification.For("user", user))

	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/api/v1/notifications/%d", notification.ID), nil).
		AssertOK().
		AssertJSONPathWhere("read_at", func(readAt string) bool { return readAt != "" })
}

func TestNobodyReadsSomeoneElsesNotification(t *testing.T) {
	client := tests.New(t)
	stranger := client.Create(factories.User)
	notification := client.Create(factories.Notification)

	client.ActingAs(&stranger).PatchJSON(fmt.Sprintf("/api/v1/notifications/%d", notification.ID), nil).AssertNotFound()
}

func TestMarkAllReadClearsTheBell(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(3, factories.Notification.For("user", user))
	other := client.Create(factories.Notification)

	client.ActingAs(&user).DeleteJSON("/api/v1/notifications/unread").AssertNoContent()

	client.ActingAs(&user).GetJSON("/api/v1/notifications/unread").AssertJSONPath("unread", float64(0))
	untouched, err := model.Find[models.Notification](client.Context(), other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if untouched.ReadAt != nil {
		t.Errorf("another user's notification was marked read")
	}
}

func TestOwnersSeePendingProposalCounts(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner).State(factories.TitleVerified))
	client.CreateMany(2, factories.Proposal.For("property", property))
	client.Create(factories.Proposal.For("property", property).State(factories.Withdrawn))

	client.ActingAs(&owner).GetJSON("/api/v1/properties").
		AssertOK().
		AssertJSONPath("data.0.proposals_count", float64(2))
}
