package factories

import (
	"fmt"
	"time"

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
		Title:        fmt.Sprintf("%s plot, %s", place.area, place.city),
		State:        place.state,
		City:         place.city,
		Area:         place.area,
		PlotSizeSqm:  int64(fake.Number(300, 5000)),
		IntendedUse:  use,
		Description:  fake.Paragraph(),
		DesiredTerms: new(fake.Sentence()),
	}
}).For("owner", User)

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

var PropertyPhoto = factory.New(func(fake *factory.Faker) models.PropertyPhoto {
	return models.PropertyPhoto{
		Path:     fmt.Sprintf("properties/photos/%s.jpg", fake.ULID()),
		Position: int64(fake.Number(0, 9)),
	}
}).For("property", Property)

var PropertyDocument = factory.New(func(fake *factory.Faker) models.PropertyDocument {
	return models.PropertyDocument{
		Type:         pick(fake, []models.DocumentType{models.CertificateOfOccupancy, models.SurveyPlan, models.Deed}),
		Path:         fmt.Sprintf("properties/documents/%s.pdf", fake.ULID()),
		OriginalName: "title-document.pdf",
		Mime:         "application/pdf",
		Size:         int64(fake.Number(50_000, 2_000_000)),
	}
}).For("property", Property)
