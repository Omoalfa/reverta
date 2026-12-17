// Package uploads keeps private files that belong to a deal.
package uploads

import (
	"path"

	"go.laravel.com/date"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// DocumentForm is one PDF or photo.
type DocumentForm struct {
	Document *web.Upload `json:"document"`
}

func (f *DocumentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Document, rule.Required, rule.Mimes("pdf", "jpg", "jpeg", "png"), rule.Max(20480)))
}

// Keep puts the request's document on the private disk, where only signed links reach it, and hands it to attach. If attach
// refuses it, the file is deleted again.
func Keep(r *web.Request, kind string, attach func(models.File) error) error {
	form, err := r.Validate[DocumentForm]()
	if err != nil {
		return err
	}

	disk := storage.Use("local")
	stored, err := form.Document.Store(r, disk, "uploads")
	if err != nil {
		return err
	}
	if err := attach(models.File{
		Key:          path.Base(stored),
		Type:         kind,
		OriginalName: form.Document.Name,
		Mime:         form.Document.ContentType(),
		Size:         form.Document.Size,
		UploadedAt:   date.Now(r),
	}); err != nil {
		_ = disk.Delete(r, stored)
		return err
	}

	return nil
}
