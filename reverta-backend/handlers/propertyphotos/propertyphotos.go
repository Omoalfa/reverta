package propertyphotos

import (
	"net/http"
	"path"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/properties"
	"app/models"
	"app/policies"
)

const maxPhotos = 20

type AddPhoto struct {
	Photo *web.Upload `json:"photo"`
}

func (f *AddPhoto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Photo, rule.Required, rule.Image, rule.Max(10240)),
	)
}

func Store(r *web.Request) *web.Response {
	property, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AddPhoto]()
	if err != nil {
		return web.Fail(err)
	}
	if len(property.Photos.V) >= maxPhotos {
		var invalid validation.Errors
		invalid.Add("photo", "A property can have at most 20 photos. Remove one to add another.")

		return web.InvalidErrors(invalid)
	}

	disk := storage.Use("public")
	stored, err := form.Photo.Store(r, disk, "uploads")
	if err != nil {
		return web.Fail(err)
	}
	photo := models.File{
		Key:          path.Base(stored),
		OriginalName: form.Photo.Name,
		Mime:         form.Photo.ContentType(),
		Size:         form.Photo.Size,
		UploadedAt:   date.Now(r),
	}

	appended, err := models.FileAppended("photos", photo)
	if err == nil {
		_, err = model.Query[models.Property]().WhereEq("id", property.ID).Update(r, db.Values{"photos": appended})
	}
	if err != nil {
		_ = disk.Delete(r, stored)
		return web.Fail(err)
	}

	return properties.Respond(r, property.ID, http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	property, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}

	photo, ok := models.FindFile(property.Photos.V, r.PathValue("photo"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	_, err = model.Query[models.Property]().WhereEq("id", property.ID).
		Update(r, db.Values{"photos": models.FileRemoved("photos", photo.Key)})
	if err != nil {
		return web.Fail(err)
	}
	if err := storage.Use("public").Delete(r, photo.Path()); err != nil {
		return web.Fail(err)
	}

	return properties.Respond(r, property.ID, http.StatusOK)
}

func editable(r *web.Request) (models.Property, error) {
	property, err := model.FromRoute[models.Property](r, "property")
	if err != nil {
		return property, err
	}

	return property, auth.Authorize(r, policies.UpdateProperty(&property))
}
