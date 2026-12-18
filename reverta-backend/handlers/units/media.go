package units

import (
	"fmt"
	"net/http"
	"path"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// AddFile puts a photo or video on the unit. Column is "photos" or "videos", and field the form field it came in.
func AddFile(r *web.Request, unit models.Unit, column, field string, upload *web.Upload, limit int) *web.Response {
	disk := storage.Use("public")
	stored, err := upload.Store(r, disk, "uploads")
	if err != nil {
		return web.Fail(err)
	}
	added, err := models.FileAppended(column, models.File{
		Key:          path.Base(stored),
		OriginalName: upload.Name,
		Mime:         upload.ContentType(),
		Size:         upload.Size,
		UploadedAt:   date.Now(r),
	})
	var changed int64
	if err == nil {
		// The limit is checked as the file goes on, so uploads at the same time can't pass it together.
		changed, err = model.Query[models.Unit]().WhereEq("id", unit.ID).
			WhereRaw("jsonb_array_length("+column+") < ?", limit).
			Update(r, db.Values{column: added})
	}
	if err != nil || changed == 0 {
		_ = disk.Delete(r, stored)
	}
	if err != nil {
		return web.Fail(err)
	}
	if changed == 0 {
		var invalid validation.Errors
		invalid.Add(field, fmt.Sprintf("A unit can have at most %d %s. Remove one to add another.", limit, column))

		return web.InvalidErrors(invalid)
	}

	return Respond(r, unit.ID, http.StatusCreated)
}

// RemoveFile takes the photo or video in the URL off the unit and deletes it.
func RemoveFile(r *web.Request, column string, files func(models.Unit) []models.File) *web.Response {
	unit, err := Managed(r)
	if err != nil {
		return web.Fail(err)
	}
	file, ok := models.FindFile(files(unit), r.PathValue("file"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := model.Query[models.Unit]().WhereEq("id", unit.ID).Update(r, db.Values{column: models.FileRemoved(column, file.Key)}); err != nil {
		return web.Fail(err)
	}
	if err := storage.Use("public").Delete(r, file.Path()); err != nil {
		return web.Fail(err)
	}

	return Respond(r, unit.ID, http.StatusOK)
}
