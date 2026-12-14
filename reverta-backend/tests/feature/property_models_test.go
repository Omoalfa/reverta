package feature_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPropertyKeepsItsOwnerPhotosAndTitleDocuments(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner).State(factories.WithPhotos(2), factories.WithTitleDocuments))

	loaded, err := model.Query[models.Property]().With("owner").Find(client.Context(), property.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Owner.ID != owner.ID || loaded.Owner.Role != models.Landowner {
		t.Errorf("owner = %+v, want landowner %d", loaded.Owner, owner.ID)
	}
	if len(loaded.Photos.V) != 2 {
		t.Errorf("got %d photos, want 2", len(loaded.Photos.V))
	}
	documents := loaded.Documents.V
	if len(documents) != 2 || documents[0].Type != models.CertificateOfOccupancy || documents[1].Type != models.SurveyPlan {
		t.Errorf("documents = %+v, want a C of O then a survey plan", documents)
	}
	if documents[0].Key != property.Documents.V[0].Key {
		t.Error("document key did not survive the round trip through the database")
	}
	if loaded.TitleStatus != models.TitlePending || loaded.Status != models.PropertyListed {
		t.Errorf("new property is %s/%s, want pending/listed", loaded.TitleStatus, loaded.Status)
	}
	if loaded.IsLocked() {
		t.Error("a listed property should not be locked")
	}
}

func TestNewPropertyStartsWithNoFiles(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property)

	loaded, err := model.Query[models.Property]().Find(client.Context(), property.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Photos.V == nil || len(loaded.Photos.V) != 0 || len(loaded.Documents.V) != 0 {
		t.Errorf("photos %v and documents %v, want two empty lists", loaded.Photos.V, loaded.Documents.V)
	}
}

func TestPropertyPlotSizeMustBePositive(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := factories.Property.For("owner", owner).Make(client.Context(), func(p *models.Property) {
		p.PlotSizeSqm = 0
	})

	err := model.Create(client.Context(), &property)
	if db.FailureOf(err) != db.CheckViolation {
		t.Fatalf("plot size of 0 sqm: got %v, want a check violation", err)
	}
}

func TestFileJSONNeverCarriesItsStoragePath(t *testing.T) {
	file := models.File{Key: "01JF8ZQ4C9V7XW2N3B5M6K7P8R", Type: models.Deed, OriginalName: "deed.pdf"}

	encoded, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}

	if file.Path() != "uploads/01JF8ZQ4C9V7XW2N3B5M6K7P8R" {
		t.Errorf("path = %s, want it derived from the key", file.Path())
	}
	if strings.Contains(string(encoded), file.Path()) {
		t.Errorf("file JSON reveals the storage path: %s", encoded)
	}
}

func TestPropertyWithABuildingKeepsWhatTheOwnerWantsDone(t *testing.T) {
	client := tests.New(t)
	listed := client.Create(factories.Property.State(factories.WithBuilding(models.Rebuild)))

	loaded, err := model.Find[models.Property](client.Context(), listed.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.SiteCondition != models.ExistingBuilding || loaded.DevelopmentType != models.Rebuild {
		t.Errorf("site = %s, development = %s; want existing_building, rebuild", loaded.SiteCondition, loaded.DevelopmentType)
	}
	if loaded.ExistingStructure == nil || *loaded.ExistingStructure == "" {
		t.Errorf("want the existing building described")
	}
}

func TestDevelopmentTypesFollowTheSite(t *testing.T) {
	if got := models.BareLand.DevelopmentTypes(); !slices.Equal(got, []models.DevelopmentType{models.NewBuild}) {
		t.Errorf("bare land allows %v, want only a new build", got)
	}
	if got := models.ExistingBuilding.DevelopmentTypes(); !slices.Equal(got, []models.DevelopmentType{models.Renovation, models.Rebuild}) {
		t.Errorf("an existing building allows %v, want renovation or rebuild", got)
	}
}
