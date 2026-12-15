package proposals

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/properties"
	"app/models"
	"app/policies"
)

// ProposalForm is what a developer offers. The payment and the share are pointers because zero is a real
// answer there, and must be told apart from a field left out.
type ProposalForm struct {
	LeaseYears         int64       `json:"lease_years"`
	DevelopmentPlan    string      `json:"development_plan"`
	Units              []UnitGroup `json:"units"`
	Floors             int64       `json:"floors"`
	ConstructionMonths int64       `json:"construction_months"`
	UpfrontPaymentKobo *int64      `json:"upfront_payment_kobo"`
	OwnerShareBps      *int64      `json:"owner_share_bps"`
}

const maxPaymentKobo = 100_000_000_000 * 100 // ₦100 billion

func (f *ProposalForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LeaseYears, rule.Required, rule.Between(1, 99)),
		rule.Field(&f.DevelopmentPlan, rule.Required, rule.Max(5000)),
		rule.Field(&f.Units, rule.Required, rule.Max(20), rule.Func(eachTypeOnce)),
		rule.Field(&f.Floors, rule.Required, rule.Between(1, 100)),
		rule.Field(&f.ConstructionMonths, rule.Required, rule.Between(1, 120),
			rule.When(f.LeaseYears > 0, rule.Max(f.LeaseYears*12-1).Message("Construction must finish before the lease ends."))),
		rule.Field(&f.UpfrontPaymentKobo, rule.Required, rule.Between(0, maxPaymentKobo)),
		rule.Field(&f.OwnerShareBps, rule.Required, rule.Between(0, 10_000)),
	)
}

type UnitGroup struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

func (g *UnitGroup) Rules() validation.Rules {
	return validation.For(g,
		rule.Field(&g.Type, rule.Required, rule.Max(100)),
		rule.Field(&g.Count, rule.Required, rule.Between(1, 10_000)),
	)
}

// eachTypeOnce keeps one row per kind of unit, so "2-bed flat" isn't counted in two places.
func eachTypeOnce(_ context.Context, field validation.Field) error {
	groups, _ := field.Value.([]UnitGroup)
	seen := map[string]bool{}
	for _, group := range groups {
		name := strings.ToLower(strings.TrimSpace(group.Type))
		if name != "" && seen[name] {
			return field.Fail("List each kind of unit once.")
		}
		seen[name] = true
	}

	return nil
}

// ProposalView is a proposal with its property as the developer may see it.
type ProposalView struct {
	models.Proposal
	Property *properties.PropertyView `json:"property,omitempty"`
}

// Index lists the developer's own proposals, newest first, whatever became of them.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ListProposals()); err != nil {
		return web.Fail(err)
	}

	page, err := model.Query[models.Proposal]().
		WhereEq("developer_id", models.CurrentUser(r).ID).
		With("property").
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	var presentErr error
	views := page.Map(func(proposal models.Proposal) ProposalView {
		property, err := properties.Present(r, *proposal.Property)
		if err != nil {
			presentErr = err
		}
		return ProposalView{Proposal: proposal, Property: &property}
	})
	if presentErr != nil {
		return web.Fail(presentErr)
	}

	return web.JSON(views)
}

func Store(r *web.Request) *web.Response {
	property, err := model.FromRoute[models.Property](r, "property")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.CreateProposal(&property)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProposalForm]()
	if err != nil {
		return web.Fail(err)
	}

	units := make([]models.UnitGroup, len(form.Units))
	for i, group := range form.Units {
		units[i] = models.UnitGroup(group)
	}

	proposal, err := actions.SubmitProposal(r, models.Proposal{
		PropertyID:         property.ID,
		DeveloperID:        models.CurrentUser(r).ID,
		LeaseYears:         form.LeaseYears,
		DevelopmentPlan:    form.DevelopmentPlan,
		Units:              db.NewJSON(units),
		Floors:             form.Floors,
		ConstructionMonths: form.ConstructionMonths,
		UpfrontPaymentKobo: *form.UpfrontPaymentKobo,
		OwnerShareBps:      *form.OwnerShareBps,
	})
	switch {
	case errors.Is(err, actions.ErrListingClosed):
		return web.Fail(web.Errorf(http.StatusConflict, "This property is no longer open to proposals."))
	case errors.Is(err, actions.ErrAlreadyProposed):
		return web.Fail(web.Errorf(http.StatusConflict, "You already have a proposal waiting on this property. Withdraw it to send a new one."))
	case err != nil:
		return web.Fail(err)
	}

	return web.JSON(proposal).WithStatus(http.StatusCreated)
}
