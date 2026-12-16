package proposals

import (
	"context"
	"errors"
	"fmt"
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
	OwnerUnits         []UnitGroup `json:"owner_units"`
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
		rule.Field(&f.OwnerUnits, rule.Max(20), rule.Func(eachTypeOnce), partOf(f.Units)),
		rule.Field(&f.Floors, rule.Required, rule.Between(1, 100)),
		rule.Field(&f.ConstructionMonths, rule.Required, rule.Between(1, 120),
			// The lease covers construction, and has to leave time to earn rent after it.
			rule.When(f.LeaseYears > 0, rule.Max(f.LeaseYears*12-1).Message("Construction must finish before the lease ends."))),
		rule.Field(&f.UpfrontPaymentKobo, rule.Required, rule.Between(0, maxPaymentKobo)),
		rule.Field(&f.OwnerShareBps, rule.Required, rule.Between(0, 10_000)),
	)
}

func (f *ProposalForm) terms() models.ProposalTerms {
	return models.ProposalTerms{
		LeaseYears:         f.LeaseYears,
		DevelopmentPlan:    f.DevelopmentPlan,
		Units:              unitGroups(f.Units),
		OwnerUnits:         unitGroups(f.OwnerUnits),
		Floors:             f.Floors,
		ConstructionMonths: f.ConstructionMonths,
		UpfrontPaymentKobo: *f.UpfrontPaymentKobo,
		OwnerShareBps:      *f.OwnerShareBps,
	}
}

func unitGroups(rows []UnitGroup) db.JSON[[]models.UnitGroup] {
	groups := make([]models.UnitGroup, len(rows))
	for i, row := range rows {
		groups[i] = models.UnitGroup(row)
	}

	return db.NewJSON(groups)
}

// VersionForm says which version of a proposal someone was looking at when they acted on it.
type VersionForm struct {
	Version int64 `json:"version"`
}

func (f *VersionForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Required))
}

type UnitGroup struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

// kind is the type without the differences that don't matter: "Shop" and "shop " are one kind.
func (g UnitGroup) kind() string {
	return strings.ToLower(strings.TrimSpace(g.Type))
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
		name := group.kind()
		if name != "" && seen[name] {
			return field.Fail("List each kind of unit once.")
		}
		seen[name] = true
	}

	return nil
}

// partOf keeps the owner's units within the building: only kinds it has, and no more of each than are built.
func partOf(building []UnitGroup) rule.Func {
	return func(_ context.Context, field validation.Field) error {
		built := map[string]int64{}
		for _, group := range building {
			built[group.kind()] = group.Count
		}

		owners, _ := field.Value.([]UnitGroup)
		for _, group := range owners {
			count, found := built[group.kind()]
			if !found {
				return field.Fail(fmt.Sprintf("The building has no %q.", group.Type))
			}
			if group.Count > count {
				return field.Fail(fmt.Sprintf("The building has %d of %q, so the owner can't get %d.", count, group.Type, group.Count))
			}
		}

		return nil
	}
}

// ProposalView is a proposal with its property as the person asking may see it. The developer goes by name
// only: contact details stay private until there is a deal.
type ProposalView struct {
	models.Proposal
	Property  *properties.PropertyView `json:"property,omitempty"`
	Developer *DeveloperName           `json:"developer,omitempty"`
	// DealID is set once the proposal has been accepted.
	DealID int64 `json:"deal_id,omitzero"`
}

type DeveloperName struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// WithDeveloper presents a proposal whose developer is loaded, without its property.
func WithDeveloper(proposal models.Proposal) ProposalView {
	return ProposalView{
		Proposal:  proposal,
		Developer: &DeveloperName{ID: proposal.Developer.ID, Name: proposal.Developer.Name},
	}
}

// Index lists the developer's own proposals, newest first, whatever became of them.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ListProposals()); err != nil {
		return web.Fail(err)
	}

	page, err := model.Query[models.Proposal]().
		WhereEq("developer_id", models.CurrentUser(r).ID).
		With("property", "developer", "deal").
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	var presentErr error
	views := page.Map(func(proposal models.Proposal) ProposalView {
		view, err := present(r, proposal)
		if err != nil {
			presentErr = err
		}
		return view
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

	proposal, err := actions.SubmitProposal(r, property.ID, models.CurrentUser(r).ID, form.terms())
	if err != nil {
		return web.Fail(Conflict(err))
	}

	return web.JSON(proposal).WithStatus(http.StatusCreated)
}

// Show gives a proposal and its history to the developer who made it and the owner it was made to.
func Show(r *web.Request) *web.Response {
	proposal, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewProposal(&proposal)); err != nil {
		return web.Fail(err)
	}

	view, err := present(r, proposal)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view)
}

// Update sends the owner a new version of an open proposal.
func Update(r *web.Request) *web.Response {
	proposal, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReviseProposal(&proposal)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProposalForm]()
	if err != nil {
		return web.Fail(err)
	}
	edited, err := r.Validate[VersionForm]()
	if err != nil {
		return web.Fail(err)
	}

	proposal, err = actions.ReviseProposal(r, proposal, edited.Version, form.terms())
	if err != nil {
		return web.Fail(Conflict(err))
	}

	return web.JSON(proposal)
}

// FromRoute finds the proposal in the URL with its developer and its property, which policies need to know the owner.
func FromRoute(r *web.Request) (models.Proposal, error) {
	proposal, err := model.FromRoute[models.Proposal](r, "proposal")
	if err != nil {
		return proposal, err
	}

	return model.Query[models.Proposal]().With("property", "developer", "deal").Find(r, proposal.ID)
}

// Conflict turns an action's refusal into a 409 that says what to do. Other errors pass through.
func Conflict(err error) error {
	for refusal, message := range map[error]string{
		actions.ErrListingClosed:   "This property isn't open to proposals right now.",
		actions.ErrAlreadyProposed: "You already have an open proposal on this property. Revise that one instead.",
		actions.ErrProposalClosed:  "This proposal is no longer open.",
		actions.ErrProposalMovedOn: "This proposal has changed since you opened it. Review the latest version first.",
		actions.ErrSameTerms:       "Change at least one term before sending a new version.",
	} {
		if errors.Is(err, refusal) {
			return web.Errorf(http.StatusConflict, "%s", message)
		}
	}

	return err
}

func present(r *web.Request, proposal models.Proposal) (ProposalView, error) {
	property, err := properties.Present(r, *proposal.Property)

	view := WithDeveloper(proposal)
	view.Property = &property
	if proposal.Deal != nil {
		view.DealID = proposal.Deal.ID
	}

	return view, err
}
