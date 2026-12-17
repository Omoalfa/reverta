package admindisputes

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
)

const (
	kept = "kept"
	lost = "lost"
)

// Outcome is how the bank decided a dispute, and how the admin knows.
type Outcome struct {
	Outcome string `json:"outcome"`
	Note    string `json:"note"`
}

func (f *Outcome) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Outcome, rule.Required, rule.In(kept, lost)),
		rule.Field(&f.Note, rule.Required, rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Outcome]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.CloseDispute(r, payment.ID, models.CurrentUser(r).ID, form.Outcome == kept, strings.TrimSpace(form.Note))
	if errors.Is(err, actions.ErrNoOpenDispute) {
		var invalid validation.Errors
		invalid.Add("outcome", "This dispute has already been closed.")

		return web.InvalidErrors(invalid)
	}
	if err != nil {
		return web.Fail(err)
	}

	message := "Dispute closed. The money is free to move again."
	if form.Outcome == lost {
		message = "Dispute closed. The money has been taken off the books."
	}
	inertia.Flash(r, "toast", message)

	return web.Redirect("/admin/escrow")
}
