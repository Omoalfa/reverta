package seeders

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
)

const demoOwnerEmail = "chidi@reverta.test"

// demo fills a local database with listings to click through: two titles waiting for review and one
// already verified, with real placeholder files behind every link. It never runs in production, and does
// nothing if its owner already exists, so seeding twice doesn't duplicate it.
func demo(ctx context.Context) error {
	if config.From(ctx).App.Env == config.Production {
		return nil
	}
	if seeded, err := model.Query[models.User]().WhereEq("email", demoOwnerEmail).Exists(ctx); err != nil || seeded {
		return err
	}

	owner, err := factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Chidi Okeke"
		u.Email = demoOwnerEmail
	})
	if err != nil {
		return err
	}
	if _, err := factories.User.State(factories.AsDeveloper).Create(ctx, func(u *models.User) {
		u.Name = "Tunde Bello"
		u.Email = "tunde@reverta.test"
	}); err != nil {
		return err
	}

	listings := []struct {
		states   []func(*factory.Faker, *models.Property)
		fill     func(*models.Property)
		photos   int
		docTypes []string
	}{
		{
			fill: func(p *models.Property) {
				p.Title, p.State, p.City, p.Area = "Corner plot off Admiralty Way", "Lagos", "Lagos", "Lekki Phase 1"
				p.Address = new("Plot 14, Admiralty Way")
				p.PlotSizeSqm = 900
				p.IntendedUse = models.Residential
			},
			photos:   2,
			docTypes: []string{models.CertificateOfOccupancy, models.SurveyPlan},
		},
		{
			states: []func(*factory.Faker, *models.Property){factories.WithBuilding(models.Rebuild)},
			fill: func(p *models.Property) {
				p.Title, p.State, p.City, p.Area = "Old bungalow on Bodija Road", "Oyo", "Ibadan", "Bodija"
				p.Address = new("27 Bodija Road")
				p.PlotSizeSqm = 1200
				p.IntendedUse = models.MixedUse
			},
			photos:   1,
			docTypes: []string{models.Deed},
		},
		{
			states: []func(*factory.Faker, *models.Property){factories.WithBuilding(models.Renovation), factories.TitleVerified},
			fill: func(p *models.Property) {
				p.Title, p.State, p.City, p.Area = "Office block in Wuse 2", "FCT", "Abuja", "Wuse 2"
				p.Address = new("8 Aminu Kano Crescent")
				p.PlotSizeSqm = 1500
				p.IntendedUse = models.Commercial
			},
			photos:   2,
			docTypes: []string{models.CertificateOfOccupancy},
		},
	}

	for _, listing := range listings {
		photos, err := storeDemoFiles(ctx, "public", listing.photos, "")
		if err != nil {
			return err
		}
		var documents []models.File
		for _, docType := range listing.docTypes {
			files, err := storeDemoFiles(ctx, "local", 1, docType)
			if err != nil {
				return err
			}
			documents = append(documents, files...)
		}

		_, err = factories.Property.For("owner", owner).State(listing.states...).Create(ctx, func(p *models.Property) {
			listing.fill(p)
			p.Photos = db.NewJSON(photos)
			p.Documents = db.NewJSON(documents)
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// storeDemoFiles writes count placeholder files to a disk: PNG photos when docType is empty, PDFs otherwise.
func storeDemoFiles(ctx context.Context, disk string, count int, docType string) ([]models.File, error) {
	files := make([]models.File, 0, count)
	for i := range count {
		name, mime, ext := "site-photo.png", "image/png", "png"
		contents, err := demoPhoto(i)
		if docType != "" {
			name, mime, ext = docType+".pdf", "application/pdf", "pdf"
			contents = demoPDF
		}
		if err != nil {
			return nil, err
		}

		file := models.File{
			Key:          str.ULID() + "." + ext,
			Type:         docType,
			OriginalName: name,
			Mime:         mime,
			Size:         int64(len(contents)),
			UploadedAt:   time.Now(),
		}
		if err := storage.Use(disk).Put(ctx, file.Path(), contents); err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	return files, nil
}

// demoPhoto is a flat tile in one of the brand's colours, standing in for a site photo.
func demoPhoto(i int) ([]byte, error) {
	tones := []color.RGBA{{0x0e, 0x5e, 0x4a, 0xff}, {0xe0, 0x7b, 0x52, 0xff}}
	img := image.NewRGBA(image.Rect(0, 0, 800, 600))
	for y := range 600 {
		for x := range 800 {
			img.Set(x, y, tones[i%len(tones)])
		}
	}

	var buf bytes.Buffer
	err := png.Encode(&buf, img)

	return buf.Bytes(), err
}

var demoPDF = []byte("%PDF-1.4\n1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj\n" +
	"2 0 obj << /Type /Pages /Kids [3 0 R] /Count 1 >> endobj\n" +
	"3 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >> endobj\n" +
	"trailer << /Root 1 0 R >>\n%%EOF\n")
