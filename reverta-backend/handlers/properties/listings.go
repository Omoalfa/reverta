package properties

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Filters narrow a list of listings, for the portal and the admin alike. Bad values are dropped rather than
// failing the request.
type Filters struct {
	Search          string                 `json:"q"`
	TitleStatus     models.TitleStatus     `json:"title_status"`
	Status          models.PropertyStatus  `json:"status"`
	State           string                 `json:"state"`
	City            string                 `json:"city"`
	SiteCondition   models.SiteCondition   `json:"site_condition"`
	DevelopmentType models.DevelopmentType `json:"development_type"`
	IntendedUse     models.IntendedUse     `json:"intended_use"`
	MinSqm          int64                  `json:"min_sqm"`
	MaxSqm          int64                  `json:"max_sqm"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.TitleStatus, rule.In(models.TitlePending, models.TitleVerified, models.TitleRejected)),
		rule.Field(&f.Status, rule.In(models.PropertyListed, models.PropertyInTalks, models.PropertyInDeal, models.PropertyDeveloped, models.PropertyHandedBack)),
		rule.Field(&f.State, rule.In(models.NigerianStates...)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.SiteCondition, rule.In(models.BareLand, models.ExistingBuilding)),
		rule.Field(&f.DevelopmentType, rule.In(models.NewBuild, models.Renovation, models.Rebuild)),
		rule.Field(&f.IntendedUse, rule.In(models.Residential, models.Commercial, models.MixedUse, models.Industrial)),
		rule.Field(&f.MinSqm, rule.Min(1)),
		rule.Field(&f.MaxSqm, rule.Min(1)),
	)
}

type builder = *model.Builder[models.Property]

// Listings is the one place that decides which listings a user sees: owners their own, developers those open
// to them, admins every one. The filters then narrow that set the same way for everyone.
func Listings(user *models.User, filters Filters) (builder, error) {
	query := model.Query[models.Property]()

	switch user.Role {
	case models.Landowner:
		query = query.WhereEq("owner_id", user.ID)
	case models.Developer:
		query = query.Scope(models.OpenToDevelopers)
	case models.Admin:
	default:
		return nil, web.Errorf(http.StatusForbidden, "This action is unauthorized.")
	}

	query = query.
		When(filters.Search != "", func(q builder) builder {
			pattern := "%" + filters.Search + "%"
			return q.WhereGroup(func(q builder) builder {
				return q.WhereLike("title", pattern, false).
					OrWhereLike("area", pattern, false).
					OrWhereLike("city", pattern, false)
			})
		}).
		When(filters.TitleStatus != "", func(q builder) builder { return q.WhereEq("title_status", filters.TitleStatus) }).
		When(filters.Status != "", func(q builder) builder { return q.WhereEq("status", filters.Status) }).
		When(filters.State != "", func(q builder) builder { return q.WhereEq("state", filters.State) }).
		When(filters.City != "", func(q builder) builder { return q.WhereLike("city", filters.City+"%", false) }).
		When(filters.SiteCondition != "", func(q builder) builder { return q.WhereEq("site_condition", filters.SiteCondition) }).
		When(filters.DevelopmentType != "", func(q builder) builder { return q.WhereEq("development_type", filters.DevelopmentType) }).
		When(filters.IntendedUse != "", func(q builder) builder { return q.WhereEq("intended_use", filters.IntendedUse) }).
		When(filters.MinSqm > 0, func(q builder) builder { return q.WhereGe("plot_size_sqm", filters.MinSqm) }).
		When(filters.MaxSqm > 0, func(q builder) builder { return q.WhereLe("plot_size_sqm", filters.MaxSqm) })

	// The review queue is worked oldest first; everything else reads newest first.
	if filters.TitleStatus == models.TitlePending {
		return query.OrderBy("created_at"), nil
	}

	return query.Latest("created_at"), nil
}
