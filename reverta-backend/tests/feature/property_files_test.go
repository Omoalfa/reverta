package feature_test

import (
	"fmt"
	"net/url"
	"path"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/handlers/properties"
	"app/models"
	"app/tests"
)

var pdf = []byte("%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n")

func titleDocument(docType string) (url.Values, webtest.File) {
	return url.Values{"type": {docType}}, webtest.File{Field: "document", Name: "c-of-o.pdf", Content: pdf}
}

// localPath turns an absolute link from the API into a path the test client can request.
func localPath(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}

	return u.RequestURI()
}

func TestOwnerAddsAPhoto(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner))

	res := client.ActingAs(&owner).Upload(fmt.Sprintf("/api/v1/properties/%d/photos", property.ID), nil,
		webtest.FakeImage("photo", "front.png", 800, 600)).
		AssertCreated().
		AssertJSONCount("photos", 1).
		AssertJSONPath("photos.0.original_name", "front.png")

	view := res.JSON[properties.PropertyView]()
	client.Disk("public").AssertExists(view.Photos[0].Path())
	client.Get(localPath(t, view.Photos[0].URL)).AssertOK()
}

func TestPhotosMustBeImages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner))

	client.ActingAs(&owner).Upload(fmt.Sprintf("/api/v1/properties/%d/photos", property.ID), nil,
		webtest.File{Field: "photo", Name: "deed.pdf", Content: pdf}).
		AssertUnprocessable().
		AssertInvalid("photo")
}

func TestOwnerRemovesAPhoto(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner))
	added := client.ActingAs(&owner).Upload(fmt.Sprintf("/api/v1/properties/%d/photos", property.ID), nil,
		webtest.FakeImage("photo", "front.png", 800, 600)).JSON[properties.PropertyView]().Photos[0]

	client.ActingAs(&owner).DeleteJSON(fmt.Sprintf("/api/v1/properties/%d/photos/%s", property.ID, added.Key)).
		AssertOK().
		AssertJSONCount("photos", 0)

	client.Disk("public").AssertMissing(added.Path())
}

func TestUploadingATitleDocumentSendsTheTitleBackForReview(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner).State(factories.TitleVerified))
	fields, file := titleDocument(models.CertificateOfOccupancy)

	res := client.ActingAs(&owner).Upload(fmt.Sprintf("/api/v1/properties/%d/documents", property.ID), fields, file).
		AssertCreated().
		AssertJSONPath("documents.0.type", "c_of_o").
		AssertJSONPath("title_status", "pending")

	client.Disk("local").AssertExists(res.JSON[properties.PropertyView]().Documents[0].Path())
}

func TestTitleDocumentLinksAreSignedAndExpire(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner))
	fields, file := titleDocument(models.SurveyPlan)
	document := client.ActingAs(&owner).Upload(fmt.Sprintf("/api/v1/properties/%d/documents", property.ID), fields, file).
		JSON[properties.PropertyView]().Documents[0]

	link := localPath(t, document.URL)
	client.Get(link).AssertOK()
	client.Get("/storage/private/local/" + path.Join("uploads", document.Key)).AssertNotFound()

	client.Travel(properties.DocumentLinkLifetime + time.Minute)
	client.Get(link).AssertNotFound()
}

func TestDevelopersSeePhotosButNotTitleDocuments(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified, factories.WithPhotos(2), factories.WithTitleDocuments), func(p *models.Property) {
		p.TitleNote = new("Checked against the Lagos registry, file 4471.")
	})

	res := client.ActingAs(&developer).GetJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID)).
		AssertOK().
		AssertJSONCount("photos", 2).
		AssertJSONMissingPath("documents").
		AssertJSONPath("title_note", nil)
	for _, document := range property.Documents.V {
		res.AssertSee(`"` + document.Type + `"`).AssertDontSee(document.Key)
	}
}

func TestOnlyTheOwnerUploadsFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public", "local"))
	stranger := client.Create(factories.User)
	property := client.Create(factories.Property)
	fields, file := titleDocument(models.Deed)

	client.ActingAs(&stranger).Upload(fmt.Sprintf("/api/v1/properties/%d/photos", property.ID), nil,
		webtest.FakeImage("photo", "front.png", 800, 600)).AssertNotFound()
	client.ActingAs(&stranger).Upload(fmt.Sprintf("/api/v1/properties/%d/documents", property.ID), fields, file).
		AssertNotFound()
}

func TestRemovingAnUnknownFileIsNotFound(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner).State(factories.WithPhotos(1)))

	client.ActingAs(&owner).DeleteJSON(fmt.Sprintf("/api/v1/properties/%d/photos/not-a-key", property.ID)).
		AssertNotFound()

	unchanged, err := model.Find[models.Property](client.Context(), property.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(unchanged.Photos.V) != 1 {
		t.Errorf("photos = %d, want 1", len(unchanged.Photos.V))
	}
}
