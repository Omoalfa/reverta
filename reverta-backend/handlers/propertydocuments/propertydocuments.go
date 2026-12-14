package propertydocuments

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

type AddDocument struct {
	Document *web.Upload `json:"document"`
	Type     string      `json:"type"`
}

func (f *AddDocument) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Document, rule.Required, rule.Mimes("pdf", "jpg", "jpeg", "png"), rule.Max(20480)),
		rule.Field(&f.Type, rule.Required,
			rule.In(models.CertificateOfOccupancy, models.SurveyPlan, models.Deed, models.OtherDocument)),
	)
}

// Title documents live on the private disk and are only reached through signed links.
func Store(r *web.Request) *web.Response {
	property, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AddDocument]()
	if err != nil {
		return web.Fail(err)
	}

	disk := storage.Use("local")
	stored, err := form.Document.Store(r, disk, "uploads")
	if err != nil {
		return web.Fail(err)
	}
	document := models.File{
		Key:          path.Base(stored),
		Type:         form.Type,
		OriginalName: form.Document.Name,
		Mime:         form.Document.ContentType(),
		Size:         form.Document.Size,
		UploadedAt:   date.Now(r),
	}

	appended, err := models.FileAppended("documents", document)
	if err == nil {
		err = updateDocuments(r, property.ID, appended)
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

	document, ok := models.FindFile(property.Documents.V, r.PathValue("document"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	if err := updateDocuments(r, property.ID, models.FileRemoved("documents", document.Key)); err != nil {
		return web.Fail(err)
	}
	if err := storage.Use("local").Delete(r, document.Path()); err != nil {
		return web.Fail(err)
	}

	return properties.Respond(r, property.ID, http.StatusOK)
}

// updateDocuments changes the document list and sends the title back for review: a verified title must
// always match the documents on file.
func updateDocuments(r *web.Request, propertyID int64, documents any) error {
	_, err := model.Query[models.Property]().WhereEq("id", propertyID).Update(r, db.Values{
		"documents":         documents,
		"title_status":      models.TitlePending,
		"title_note":        nil,
		"title_reviewed_by": nil,
		"title_reviewed_at": nil,
	})

	return err
}

func editable(r *web.Request) (models.Property, error) {
	property, err := model.FromRoute[models.Property](r, "property")
	if err != nil {
		return property, err
	}

	return property, auth.Authorize(r, policies.UpdateProperty(&property))
}
