package adminsignedcopies

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

const (
	fine  = "fine"
	wrong = "wrong"
)

// Review is what the admin found when they compared a reported copy with the agreement.
type Review struct {
	Outcome string `json:"outcome"`
	Note    string `json:"note"`
}

func (f *Review) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Outcome, rule.Required, rule.In(fine, wrong)),
		rule.Field(&f.Note, rule.Required, rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	deal, err := model.FromRoute[models.Deal](r, "deal")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Review]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ReviewSignedCopy(r, services.From(r).EscrowDays, deal.ID, models.CurrentUser(r).ID, form.Outcome == wrong, strings.TrimSpace(form.Note))
	if errors.Is(err, actions.ErrNoCopyReport) {
		var invalid validation.Errors
		invalid.Add("outcome", "This report has already been settled.")

		return web.InvalidErrors(invalid)
	}
	if err != nil {
		return web.Fail(err)
	}

	message := "Report closed. The owner’s confirmation stands."
	if form.Outcome == wrong {
		message = "The owner’s confirmation is cancelled."
	}
	inertia.Flash(r, "toast", message)

	return web.Redirect("/admin/escrow")
}
