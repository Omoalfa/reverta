// Package tenancies lets a unit to a tenant, and changes when they leave.
package tenancies

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/handlers/units"
	"app/models"
	"app/policies"
)

const maxRentKobo = 100_000_000_000 * 100 // ₦100 billion

// TenancyForm is the tenant and what they agreed to pay. A daily let needs its check-out date.
type TenancyForm struct {
	TenantName  string           `json:"tenant_name"`
	TenantPhone string           `json:"tenant_phone"`
	TenantEmail string           `json:"tenant_email"`
	RentKobo    int64            `json:"rent_kobo"`
	RentCycle   models.RentCycle `json:"rent_cycle"`
	StartDate   date.Date        `json:"start_date"`
	EndDate     *date.Date       `json:"end_date"`
}

func (f *TenancyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TenantName, rule.Required, rule.Max(255)),
		rule.Field(&f.TenantPhone, rule.Required, rule.Regex(`^\+?[0-9]{10,15}$`)),
		rule.Field(&f.TenantEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.RentKobo, rule.Required, rule.Between(1, maxRentKobo)),
		rule.Field(&f.RentCycle, rule.Required, rule.In(models.RentPerYear, models.RentPerMonth, models.RentPerDay)),
		rule.Field(&f.StartDate, rule.Required, rule.Func(withinYears(10))),
		rule.Field(&f.EndDate, rule.When(f.RentCycle == models.RentPerDay, rule.Required.Message("Give the check-out date of a daily let.")), rule.After(&f.StartDate)),
	)
}

// withinYears keeps a date in reach: a tenancy entered from the past, or one agreed for the coming year.
func withinYears(years int) rule.Func {
	return func(ctx context.Context, field validation.Field) error {
		day, _ := field.Value.(date.Date)
		today := date.Today(ctx)
		if day.Before(today.AddYears(-years)) || day.After(today.AddYears(1)) {
			return field.Fail("Choose a date within the last 10 years or the coming year.")
		}

		return nil
	}
}

// Store lets the unit to a tenant.
func Store(r *web.Request) *web.Response {
	unit, err := units.Managed(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TenancyForm]()
	if err != nil {
		return web.Fail(err)
	}
	tenancy := models.Tenancy{
		TenantName: strings.TrimSpace(form.TenantName), TenantPhone: form.TenantPhone,
		RentKobo: form.RentKobo, RentCycle: form.RentCycle, StartDate: form.StartDate, EndDate: form.EndDate,
	}
	if email := strings.TrimSpace(form.TenantEmail); email != "" {
		tenancy.TenantEmail = &email
	}
	if err := actions.StartTenancy(r, unit, &tenancy); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return units.Detail(r, unit.ID, http.StatusCreated)
}

// EndForm is the day the tenant leaves, or none for a tenancy that runs on.
type EndForm struct {
	EndDate *date.Date `json:"end_date"`

	tenancy models.Tenancy
}

func (f *EndForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EndDate, rule.When(f.tenancy.RentCycle == models.RentPerDay, rule.Required.Message("A daily let needs its check-out date.")),
			rule.After(f.tenancy.StartDate).Message("Choose a day after the tenancy started.")),
	)
}

// Update changes when the tenant leaves: earlier, later, or not set.
func Update(r *web.Request) *web.Response {
	tenancy, err := model.FromRoute[models.Tenancy](r, "tenancy")
	if err != nil {
		return web.Fail(err)
	}
	unit, err := model.Find[models.Unit](r, tenancy.UnitID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageUnit(&unit)); err != nil {
		return web.Fail(err)
	}

	form := EndForm{tenancy: tenancy}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if err := actions.SetTenancyEnd(r, tenancy, form.EndDate); err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return units.Detail(r, unit.ID, http.StatusOK)
}
