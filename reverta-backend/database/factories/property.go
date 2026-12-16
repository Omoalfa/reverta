package factories

import (
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

type location struct{ state, city, area string }

var locations = []location{
	{"Lagos", "Lagos", "Lekki Phase 1"},
	{"Lagos", "Lagos", "Ikoyi"},
	{"Lagos", "Ikeja", "GRA"},
	{"FCT", "Abuja", "Wuse 2"},
	{"FCT", "Abuja", "Gwarinpa"},
	{"Oyo", "Ibadan", "Bodija"},
	{"Rivers", "Port Harcourt", "Old GRA"},
	{"Enugu", "Enugu", "Independence Layout"},
}

var Property = factory.New(func(fake *factory.Faker) models.Property {
	place := pick(fake, locations)
	use := pick(fake, []models.IntendedUse{models.Residential, models.Commercial, models.MixedUse, models.Industrial})

	return models.Property{
		Title:           fmt.Sprintf("%s plot, %s", place.area, place.city),
		State:           place.state,
		City:            place.city,
		Area:            place.area,
		Address:         new(fmt.Sprintf("%d Unity Close", fake.Number(1, 99))),
		PlotSizeSqm:     int64(fake.Number(300, 5000)),
		IntendedUse:     use,
		SiteCondition:   models.BareLand,
		DevelopmentType: models.NewBuild,
		Description:     fake.Paragraph(),
		DesiredTerms:    new(fake.Sentence()),
	}
}).For("owner", User)

// WithBuilding lists a site that already has a building on it, to be renovated or rebuilt as the owner chooses.
func WithBuilding(development models.DevelopmentType) func(*factory.Faker, *models.Property) {
	return func(fake *factory.Faker, property *models.Property) {
		property.Title = fmt.Sprintf("%s building, %s", property.Area, property.City)
		property.SiteCondition = models.ExistingBuilding
		property.DevelopmentType = development
		property.ExistingStructure = new(pick(fake, []string{
			"Two-storey block of six flats, built 1998. Roof leaks and the plumbing needs replacing.",
			"Bungalow with boys' quarters, unoccupied for five years.",
			"Three-storey office building, structurally sound but dated inside.",
		}))
	}
}

func TitleVerified(fake *factory.Faker, property *models.Property) {
	property.TitleStatus = models.TitleVerified
	property.TitleNote = new("C of O matches the survey plan.")
	property.TitleReviewedAt = new(fake.Past(72 * time.Hour))
}

func TitleRejected(fake *factory.Faker, property *models.Property) {
	property.TitleStatus = models.TitleRejected
	property.TitleNote = new("Survey plan coordinates do not match the C of O.")
	property.TitleReviewedAt = new(fake.Past(72 * time.Hour))
}

func WithPhotos(count int) func(*factory.Faker, *models.Property) {
	return func(fake *factory.Faker, property *models.Property) {
		photos := make([]models.File, count)
		for i := range photos {
			photos[i] = fakeFile(fake, "", fmt.Sprintf("site-photo-%d.jpg", i+1), "image/jpeg")
		}

		property.Photos = db.NewJSON(photos)
	}
}

func WithTitleDocuments(fake *factory.Faker, property *models.Property) {
	property.Documents = db.NewJSON([]models.File{
		fakeFile(fake, models.CertificateOfOccupancy, "c-of-o.pdf", "application/pdf"),
		fakeFile(fake, models.SurveyPlan, "survey-plan.pdf", "application/pdf"),
	})
}

func fakeFile(fake *factory.Faker, fileType, name, mime string) models.File {
	return models.File{
		Key:          fake.ULID(),
		Type:         fileType,
		OriginalName: name,
		Mime:         mime,
		Size:         int64(fake.Number(50_000, 5_000_000)),
		UploadedAt:   fake.Past(30 * 24 * time.Hour),
	}
}
