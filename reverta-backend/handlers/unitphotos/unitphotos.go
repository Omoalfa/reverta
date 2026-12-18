package unitphotos

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/units"
	"app/models"
)

const maxPhotos = 20

type AddPhoto struct {
	Photo *web.Upload `json:"photo"`
}

func (f *AddPhoto) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Photo, rule.Required, rule.Image, rule.Max(10240)))
}

func Store(r *web.Request) *web.Response {
	unit, err := units.Managed(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AddPhoto]()
	if err != nil {
		return web.Fail(err)
	}

	return units.AddFile(r, unit, "photos", "photo", form.Photo, maxPhotos)
}

func Destroy(r *web.Request) *web.Response {
	return units.RemoveFile(r, "photos", func(unit models.Unit) []models.File { return unit.Photos.V })
}
