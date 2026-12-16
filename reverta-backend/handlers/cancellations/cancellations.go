package cancellations

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/models"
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
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CancellationForm]()
	if err != nil {
		return web.Fail(err)
	}

	deal, err = actions.EndTalks(r, deal, models.CurrentUser(r).ID, strings.TrimSpace(form.Reason))
	if err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return web.JSON(deal)
}
