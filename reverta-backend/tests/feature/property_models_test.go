package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPropertyLoadsWithOwnerPhotosAndDocuments(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner))
	client.CreateMany(2, factories.PropertyPhoto.For("property", property))
	client.Create(factories.PropertyDocument.For("property", property))

	loaded, err := model.Query[models.Property]().With("owner", "photos", "documents").Find(client.Context(), property.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Owner.ID != owner.ID || loaded.Owner.Role != models.Landowner {
		t.Errorf("owner = %+v, want landowner %d", loaded.Owner, owner.ID)
	}
	if len(loaded.Photos) != 2 || len(loaded.Documents) != 1 {
		t.Errorf("got %d photos and %d documents, want 2 and 1", len(loaded.Photos), len(loaded.Documents))
	}
	if loaded.TitleStatus != models.TitlePending || loaded.Status != models.PropertyListed {
		t.Errorf("new property is %s/%s, want pending/listed", loaded.TitleStatus, loaded.Status)
	}
	if loaded.IsLocked() {
		t.Error("a listed property should not be locked")
	}
}

func TestPropertyPlotSizeMustBePositive(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := factories.Property.For("owner", owner).Make(client.Context(), func(p *models.Property) {
		p.PlotSizeSqm = 0
	})

	if err := model.Create(client.Context(), &property); err == nil {
		t.Fatal("expected the plot size check constraint to reject 0 sqm")
	}
}

func TestTitleDocumentPathIsNeverSerialized(t *testing.T) {
	client := tests.New(t)
	document := client.Create(factories.PropertyDocument)

	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(encoded), document.Path) {
		t.Errorf("document JSON leaks the private path: %s", encoded)
	}
}
