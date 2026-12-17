package ownersignatures

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/policies"
)

// SigningForm says which version of the agreement was printed and signed.
type SigningForm struct {
	Version int64 `json:"version"`
}

func (f *SigningForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Required))
}

// Store is the owner confirming that everyone signed.
func Store(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SignAsOwner(&deal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SigningForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ConfirmOwnerSigning(r, deal.ID, form.Version); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}

func Destroy(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SignAsOwner(&deal)); err != nil {
		return web.Fail(err)
	}

	if err := actions.TakeBackOwnerSigning(r, deal.ID); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
