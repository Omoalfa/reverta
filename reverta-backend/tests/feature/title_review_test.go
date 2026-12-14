package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminSeesEveryListing(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	client.Create(factories.Property)
	client.Create(factories.Property.State(factories.TitleVerified))
	client.Create(factories.Property.State(factories.TitleRejected))

	client.ActingAs(&admin).Get("/admin/properties").
		AssertOK().
		AssertInertia("Admin/Properties/Index").
		AssertProp("properties.total", 3).
		AssertProp("awaiting_review", 1)
}

func TestTheReviewQueueListsPendingTitlesOldestFirst(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	older := client.Create(factories.Property)
	client.Create(factories.Property)
	client.Create(factories.Property.State(factories.TitleVerified))

	client.ActingAs(&admin).Get("/admin/properties?title_status=pending").
		AssertOK().
		AssertProp("properties.total", 2).
		AssertProp("properties.data.0.id", older.ID)
}

func TestAdminFiltersListings(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	building := client.Create(factories.Property.State(factories.WithBuilding(models.Renovation)), func(p *models.Property) {
		p.State, p.City, p.Area = "Oyo", "Ibadan", "Bodija"
	})
	client.Create(factories.Property, func(p *models.Property) {
		p.State, p.City, p.Area = "Lagos", "Lagos", "Ikoyi"
	})

	client.ActingAs(&admin).Get("/admin/properties?state=Oyo&site_condition=existing_building").
		AssertProp("properties.total", 1).
		AssertProp("properties.data.0.id", building.ID)
	client.ActingAs(&admin).Get("/admin/properties?q=bodija").
		AssertProp("properties.total", 1)
	client.ActingAs(&admin).Get("/admin/properties?state=Atlantis").
		AssertProp("properties.total", 2)
}

func TestAdminSeesTheTitleDocuments(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	property := client.Create(factories.Property.State(factories.WithTitleDocuments))

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/properties/%d", property.ID)).
		AssertOK().
		AssertInertia("Admin/Properties/Show").
		AssertProp("property.documents.0.type", models.CertificateOfOccupancy).
		AssertProp("owner.id", property.OwnerID)
}

func TestAdminVerifiesATitleAndTheOwnerIsTold(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	property := client.Create(factories.Property)

	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/properties/%d/title-review", property.ID),
		url.Values{"verdict": {"verified"}}).
		AssertRedirect("/admin/properties?title_status=pending")

	reviewed, err := model.Find[models.Property](client.Context(), property.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reviewed.TitleStatus != models.TitleVerified || reviewed.TitleReviewedBy == nil || *reviewed.TitleReviewedBy != admin.ID {
		t.Errorf("title = %s reviewed by %v, want verified by %d", reviewed.TitleStatus, reviewed.TitleReviewedBy, admin.ID)
	}

	notification, err := model.Query[models.Notification]().WhereEq("user_id", property.OwnerID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if notification.Type != models.NotifyTitleVerified {
		t.Errorf("notification type = %s, want %s", notification.Type, models.NotifyTitleVerified)
	}
}

func TestRejectingATitleNeedsANote(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	property := client.Create(factories.Property)
	review := fmt.Sprintf("/admin/properties/%d/title-review", property.ID)

	client.ActingAs(&admin).From(fmt.Sprintf("/admin/properties/%d", property.ID)).
		Post(review, url.Values{"verdict": {"rejected"}}).
		AssertRedirectBackWithErrors("note")

	client.ActingAs(&admin).Post(review, url.Values{"verdict": {"rejected"}, "note": {"Survey plan is missing."}}).
		AssertRedirect("/admin/properties?title_status=pending")

	rejected, err := model.Find[models.Property](client.Context(), property.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rejected.TitleStatus != models.TitleRejected || rejected.TitleNote == nil || *rejected.TitleNote != "Survey plan is missing." {
		t.Errorf("title = %s with note %v, want rejected with the note", rejected.TitleStatus, rejected.TitleNote)
	}
}

func TestATitleIsReviewedOnlyOnce(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	client.ActingAs(&admin).From(fmt.Sprintf("/admin/properties/%d", property.ID)).
		Post(fmt.Sprintf("/admin/properties/%d/title-review", property.ID), url.Values{"verdict": {"rejected"}, "note": {"Changed my mind."}}).
		AssertRedirectBackWithErrors("verdict")
}

func TestVerifiedListingIsOpenToDevelopers(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property)

	client.ActingAs(&developer).GetJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID)).AssertNotFound()

	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/properties/%d/title-review", property.ID), url.Values{"verdict": {"verified"}})

	client.ActingAs(&developer).GetJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID)).AssertOK()
}
