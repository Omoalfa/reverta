package admintitlereviews

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Review struct {
	Verdict models.TitleStatus `json:"verdict"`
	Note    *string            `json:"note"`
}

func (f *Review) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Verdict, rule.Required, rule.In(models.TitleVerified, models.TitleRejected)),
		// The owner needs to know what to fix.
		rule.Field(&f.Note, rule.When(f.Verdict == models.TitleRejected, rule.Required), rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	property, err := model.FromRoute[models.Property](r, "property")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Review]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.ReviewTitle(r, property.ID, models.CurrentUser(r), form.Verdict, form.Note)
	if errors.Is(err, actions.ErrTitleAlreadyReviewed) {
		var invalid validation.Errors
		invalid.Add("verdict", "This title has already been reviewed.")

		return web.InvalidErrors(invalid)
	}
	if err != nil {
		return web.Fail(err)
	}

	message := "Title verified. The listing is now open to developers."
	if form.Verdict == models.TitleRejected {
		message = "Title rejected. The owner has been told what to fix."
	}
	inertia.Flash(r, "toast", message)

	return web.Redirect("/admin/properties?title_status=pending")
}
