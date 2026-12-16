package properties

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type PropertyForm struct {
	Title             string                 `json:"title"`
	State             string                 `json:"state"`
	City              string                 `json:"city"`
	Area              string                 `json:"area"`
	Address           string                 `json:"address"`
	PlotSizeSqm       int64                  `json:"plot_size_sqm"`
	IntendedUse       models.IntendedUse     `json:"intended_use"`
	SiteCondition     models.SiteCondition   `json:"site_condition"`
	DevelopmentType   models.DevelopmentType `json:"development_type"`
	ExistingStructure *string                `json:"existing_structure"`
	Description       string                 `json:"description"`
	DesiredTerms      *string                `json:"desired_terms"`
}

func (f *PropertyForm) Rules() validation.Rules {
	hasBuilding := f.SiteCondition == models.ExistingBuilding

	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.State, rule.Required, rule.In(models.NigerianStates...)),
		rule.Field(&f.City, rule.Required, rule.Max(100)),
		rule.Field(&f.Area, rule.Required, rule.Max(100)),
		rule.Field(&f.Address, rule.Required, rule.Max(255)),
		rule.Field(&f.PlotSizeSqm, rule.Required, rule.Min(1), rule.Max(10_000_000)),
		rule.Field(&f.IntendedUse, rule.Required, rule.In(models.Residential, models.Commercial, models.MixedUse, models.Industrial)),
		rule.Field(&f.SiteCondition, rule.Required, rule.In(models.BareLand, models.ExistingBuilding)),
		rule.Field(&f.DevelopmentType, rule.Required, rule.In(f.SiteCondition.DevelopmentTypes()...)),
		rule.Field(&f.ExistingStructure, rule.When(hasBuilding, rule.Required), rule.Max(5000)),
		rule.Field(&f.Description, rule.Required, rule.Max(5000)),
		rule.Field(&f.DesiredTerms, rule.Max(2000)),
	)
}

func (f *PropertyForm) fill(property *models.Property) {
	property.Title = f.Title
	property.State = f.State
	property.City = f.City
	property.Area = f.Area
	property.Address = &f.Address
	property.PlotSizeSqm = f.PlotSizeSqm
	property.IntendedUse = f.IntendedUse
	property.SiteCondition = f.SiteCondition
	property.DevelopmentType = f.DevelopmentType
	property.ExistingStructure = f.ExistingStructure
	if f.SiteCondition == models.BareLand {
		property.ExistingStructure = nil
	}
	property.Description = f.Description
	property.DesiredTerms = f.DesiredTerms
}

// Index lists the listings the caller may see, narrowed by the query-string filters.
func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query, err := Listings(models.CurrentUser(r), filters)
	if err != nil {
		return web.Fail(err)
	}

	// Owners see how many proposals wait on each listing.
	if models.CurrentUser(r).Role == models.Landowner {
		query = query.WithCountQuery[models.Proposal]("proposals", func(q *model.Builder[models.Proposal]) *model.Builder[models.Proposal] {
			return q.WhereEq("status", models.ProposalPending)
		})
	}

	page, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	var presentErr error
	views := page.Map(func(property models.Property) PropertyView {
		view, err := Present(r, property)
		if err != nil {
			presentErr = err
		}
		return view
	})
	if presentErr != nil {
		return web.Fail(presentErr)
	}

	return web.JSON(views.WithQueryString())
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateProperty()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PropertyForm]()
	if err != nil {
		return web.Fail(err)
	}

	property := models.Property{OwnerID: models.CurrentUser(r).ID}
	form.fill(&property)
	if err := model.Create(r, &property); err != nil {
		return web.Fail(err)
	}

	return respond(r, property, http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	property, err := model.FromRoute[models.Property](r, "property")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewProperty(&property)); err != nil {
		return web.Fail(err)
	}

	// Developers see how many they're up against, and owners how many wait for their answer.
	counted := models.OpenProposalStatuses
	if models.CurrentUser(r).ID == property.OwnerID {
		counted = []models.ProposalStatus{models.ProposalPending}
	}
	count, err := model.Query[models.Proposal]().
		WhereEq("property_id", property.ID).
		WhereIn("status", counted).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	property.ProposalsCount = &count

	view, err := Present(r, property)
	if err != nil {
		return web.Fail(err)
	}
	if user := models.CurrentUser(r); user.Role == models.Developer {
		mine, err := model.Query[models.Proposal]().
			WhereEq("property_id", property.ID).
			WhereEq("developer_id", user.ID).
			WhereIn("status", models.OpenProposalStatuses).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		// The database allows one open proposal per developer, so this is none or one.
		if len(mine) > 0 {
			view.MyProposal = &mine[0]
		}
	}
	if property.IsLocked() {
		deals, err := model.Query[models.Deal]().
			WhereEq("property_id", property.ID).
			Where("status", "<>", models.DealCancelled).
			OrderByDesc("id").
			Limit(1).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(deals) > 0 {
			view.DealID = deals[0].ID
		}
	}

	return web.JSON(view)
}

func Update(r *web.Request) *web.Response {
	property, err := model.FromRoute[models.Property](r, "property")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateProperty(&property)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PropertyForm]()
	if err != nil {
		return web.Fail(err)
	}

	// The title was checked against the old location and size, so changing them sends it back for review.
	// Adding the address to a listing that never had one does not.
	relocated := form.State != property.State || form.City != property.City ||
		form.Area != property.Area || form.PlotSizeSqm != property.PlotSizeSqm ||
		property.Address != nil && form.Address != *property.Address
	if relocated && property.TitleStatus != models.TitlePending {
		property.TitleStatus = models.TitlePending
		property.TitleNote = nil
		property.TitleReviewedBy = nil
		property.TitleReviewedAt = nil
	}

	form.fill(&property)
	if err := model.Save(r, &property); err != nil {
		return web.Fail(err)
	}

	return respond(r, property, http.StatusOK)
}

// Respond sends the property as its owner or a developer should see it.
func respond(r *web.Request, property models.Property, status int) *web.Response {
	view, err := Present(r, property)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view).WithStatus(status)
}

// Respond reloads the property after a change to its files and sends it with fresh links.
func Respond(r *web.Request, id int64, status int) *web.Response {
	property, err := model.Find[models.Property](r, id)
	if err != nil {
		return web.Fail(err)
	}

	return respond(r, property, status)
}
