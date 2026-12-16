package agreementapprovals

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/models"
)

// ApprovalForm says which version of the agreement someone read and agrees to.
type ApprovalForm struct {
	Version int64 `json:"version"`
}

func (f *ApprovalForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Required))
}

func Store(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ApprovalForm]()
	if err != nil {
		return web.Fail(err)
	}

	agreement, err := actions.ApproveAgreement(r, deal, models.CurrentUser(r).ID, form.Version)
	if err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return web.JSON(agreement)
}
