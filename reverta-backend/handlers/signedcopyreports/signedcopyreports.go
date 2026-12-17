package signedcopyreports

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/policies"
)

// ReportForm is what the developer says is wrong with the signed copy.
type ReportForm struct {
	Problem string `json:"problem"`
}

func (f *ReportForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Problem, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SignAsDeveloper(&deal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReportForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ReportSignedCopy(r, deal.ID, strings.TrimSpace(form.Problem)); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusCreated)
}
