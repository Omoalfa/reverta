package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDemoSeederListsPropertiesWithRealFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public", "local"))

	client.Seed("demo").Seed("demo")

	listings, err := model.Query[models.Property]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(listings) != 3 {
		t.Fatalf("listings = %d, want 3 even after seeding twice", len(listings))
	}

	pending := 0
	for _, listing := range listings {
		if listing.TitleStatus == models.TitlePending {
			pending++
		}
		for _, photo := range listing.Photos.V {
			client.Disk("public").AssertExists(photo.Path())
		}
		for _, document := range listing.Documents.V {
			client.Disk("local").AssertExists(document.Path())
		}
	}
	if pending != 2 {
		t.Errorf("pending titles = %d, want 2", pending)
	}
}
