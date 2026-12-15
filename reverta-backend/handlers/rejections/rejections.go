package rejections

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/proposals"
	"app/policies"
)

// RejectionForm is the version the owner turns down, and why if they care to say.
type RejectionForm struct {
	Version int64  `json:"version"`
	Reason  string `json:"reason"`
}

func (f *RejectionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
		rule.Field(&f.Reason, rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	proposal, err := proposals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.AnswerProposal(&proposal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RejectionForm]()
	if err != nil {
		return web.Fail(err)
	}

	var reason *string
	if text := strings.TrimSpace(form.Reason); text != "" {
		reason = &text
	}

	proposal, err = actions.RejectProposal(r, proposal, form.Version, reason)
	if err != nil {
		return web.Fail(proposals.Conflict(err))
	}

	return web.JSON(proposal)
}
