package developersignatures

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

// SigningForm repeats what the developer read: the version that was signed, and the amount they are releasing (zero if the deal has no
// upfront payment).
type SigningForm struct {
	Version     int64  `json:"version"`
	ReleaseKobo *int64 `json:"release_kobo"`
}

func (f *SigningForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
		rule.Field(&f.ReleaseKobo, rule.Required, rule.Min(0)),
	)
}

// Store binds the deal and releases the money. There is no way back from it.
func Store(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SignAsDeveloper(&deal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SigningForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ConfirmDeveloperSigning(r, deal, form.Version, *form.ReleaseKobo); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return deals.Respond(r, deal.ID, http.StatusOK)
}
