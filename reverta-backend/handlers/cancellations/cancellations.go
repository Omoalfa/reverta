package cancellations

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

// CancellationForm says why talks are ending. The other side reads it.
type CancellationForm struct {
	Reason string `json:"reason"`
}

func (f *CancellationForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(1000)))
}

// Store ends the talks on an agreement. Either side may, until the deal binds them.
func Store(r *web.Request) *web.Response {
	deal, err := model.FromRoute[models.Deal](r, "deal")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewDeal(&deal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CancellationForm]()
	if err != nil {
		return web.Fail(err)
	}

	deal, err = actions.EndTalks(r, deal, models.CurrentUser(r).ID, strings.TrimSpace(form.Reason))
	if errors.Is(err, actions.ErrTalksOver) {
		return web.Fail(web.Errorf(http.StatusConflict, "These talks are already over."))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(deal)
}
