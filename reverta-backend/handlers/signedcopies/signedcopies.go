package signedcopies

import (
	"net/http"
	"path"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/models"
	"app/policies"
)

// AddCopy is one file: the whole agreement, or a photo of one of its pages.
type AddCopy struct {
	Document *web.Upload `json:"document"`
}

func (f *AddCopy) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Document, rule.Required, rule.Mimes("pdf", "jpg", "jpeg", "png"), rule.Max(20480)))
}

// Store keeps a signed copy on the private disk, where only signed links reach it.
func Store(r *web.Request) *web.Response {
	deal, err := ownersDeal(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AddCopy]()
	if err != nil {
		return web.Fail(err)
	}

	disk := storage.Use("local")
	stored, err := form.Document.Store(r, disk, "uploads")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.AddSignedCopy(r, deal.ID, models.File{
		Key:          path.Base(stored),
		Type:         models.SignedAgreement,
		OriginalName: form.Document.Name,
		Mime:         form.Document.ContentType(),
		Size:         form.Document.Size,
		UploadedAt:   date.Now(r),
	}); err != nil {
		_ = disk.Delete(r, stored)
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	deal, err := ownersDeal(r)
	if err != nil {
		return web.Fail(err)
	}

	document, ok := models.FindFile(deal.Documents.V, r.PathValue("document"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.RemoveSignedCopy(r, deal.ID, document.Key); err != nil {
		return web.Fail(deals.Conflict(err))
	}
	if err := storage.Use("local").Delete(r, document.Path()); err != nil {
		return web.Fail(err)
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}

func ownersDeal(r *web.Request) (models.Deal, error) {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return deal, err
	}

	return deal, auth.Authorize(r, policies.SignAsOwner(&deal))
}
