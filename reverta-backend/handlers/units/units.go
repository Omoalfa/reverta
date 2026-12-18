package units

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const maxRentKobo = 100_000_000_000 * 100 // ₦100 billion

// UnitForm is how a unit is offered. No rent means it isn't decided yet, and no facilities that it has the building's.
type UnitForm struct {
	Label       string           `json:"label"`
	Description string           `json:"description"`
	RentKobo    *int64           `json:"rent_kobo"`
	RentCycle   models.RentCycle `json:"rent_cycle"`
	Facilities  *[]string        `json:"facilities"`

	unit models.Unit
}

func (f *UnitForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(120),
			rule.Unique("units", "label").IgnoreCase().Where("property_id", f.unit.PropertyID).Ignore(f.unit.ID).
				Message("Another unit here already has this name.")),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.RentKobo, rule.Between(1, maxRentKobo)),
		rule.Field(&f.RentCycle, rule.Required, rule.In(models.RentPerYear, models.RentPerMonth, models.RentPerDay)),
		rule.Field(&f.Facilities, FacilityRules()...),
	)
}

// FacilityRules are for any list of facilities, a building's or a unit's.
func FacilityRules() []validation.Rule {
	return []validation.Rule{rule.Max(50), rule.Func(shortNames)}
}

func shortNames(_ context.Context, field validation.Field) error {
	var names []string
	switch value := field.Value.(type) {
	case []string:
		names = value
	case *[]string:
		if value != nil {
			names = *value
		}
	}
	for _, name := range names {
		if utf8.RuneCountInString(name) > 80 {
			return field.Fail("Keep each facility under 80 characters.")
		}
	}

	return nil
}

// Tidy trims the names and drops repeats from a list of facilities.
func Tidy(names []string) []string {
	tidy := []string{}
	seen := map[string]bool{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if key := strings.ToLower(name); !seen[key] {
			seen[key] = true
			tidy = append(tidy, name)
		}
	}

	return tidy
}

// Update is a unit's manager setting it up for rent. Rents already agreed with tenants stay as they are.
func Update(r *web.Request) *web.Response {
	unit, err := Managed(r)
	if err != nil {
		return web.Fail(err)
	}

	form := UnitForm{unit: unit}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"label": strings.TrimSpace(form.Label), "description": nil, "rent_kobo": form.RentKobo, "rent_cycle": form.RentCycle, "facilities": nil,
	}
	if description := strings.TrimSpace(form.Description); description != "" {
		values["description"] = description
	}
	if form.Facilities != nil {
		values["facilities"] = db.NewJSON(Tidy(*form.Facilities))
	}
	if _, err := model.Query[models.Unit]().WhereEq("id", unit.ID).Update(r, values); err != nil {
		return web.Fail(err)
	}

	return Respond(r, unit.ID, http.StatusOK)
}
