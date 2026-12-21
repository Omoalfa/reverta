package units

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// PeriodView is a rent period and where it stands today.
type PeriodView struct {
	models.RentPayment
	Status models.RentStatus `json:"status"`
}

// TenancyView is a tenancy with its rent, newest period first.
type TenancyView struct {
	models.Tenancy
	Periods []PeriodView `json:"periods"`
	// OwingKobo is what is unpaid on periods that have started, and OverdueKobo the part of it past the grace days.
	OwingKobo   int64 `json:"owing_kobo"`
	OverdueKobo int64 `json:"overdue_kobo"`
}

// Occupancy is a unit's tenant at a glance: the one there today, or the next to move in.
type Occupancy struct {
	TenancyID   int64      `json:"tenancy_id"`
	TenantName  string     `json:"tenant_name"`
	StartDate   date.Date  `json:"start_date"`
	EndDate     *date.Date `json:"end_date"`
	OwingKobo   int64      `json:"owing_kobo"`
	OverdueKobo int64      `json:"overdue_kobo"`
}

// UnitDetail is a unit with everyone who has rented it, newest first.
type UnitDetail struct {
	UnitView
	Tenancies []TenancyView `json:"tenancies"`
	// GraceDays is how long after rent falls due it counts as overdue.
	GraceDays int `json:"grace_days"`
}

func present(ctx context.Context, tenancy models.Tenancy, rents []models.RentPayment, today date.Date, grace int) TenancyView {
	view := TenancyView{Tenancy: tenancy, Periods: []PeriodView{}}
	for _, rent := range rents {
		status := rent.Status(today, grace)
		view.Periods = append(view.Periods, PeriodView{RentPayment: rent, Status: status})
		if rent.PeriodStart.After(today) {
			continue
		}
		owing := rent.AmountDueKobo - rent.AmountPaidKobo
		view.OwingKobo += owing
		if status == models.RentOverdue {
			view.OverdueKobo += owing
		}
	}

	return view
}

// tenanciesOf loads each unit's tenancies with their rent, newest first.
func tenanciesOf(ctx context.Context, unitIDs []int64) (map[int64][]TenancyView, error) {
	found := map[int64][]TenancyView{}
	if len(unitIDs) == 0 {
		return found, nil
	}
	tenancies, err := model.Query[models.Tenancy]().WhereIn("unit_id", unitIDs).OrderByDesc("start_date").Get(ctx)
	if err != nil || len(tenancies) == 0 {
		return found, err
	}
	ids := make([]int64, len(tenancies))
	for i, tenancy := range tenancies {
		ids[i] = tenancy.ID
	}
	rents, err := model.Query[models.RentPayment]().WhereIn("tenancy_id", ids).OrderByDesc("period_start").Get(ctx)
	if err != nil {
		return found, err
	}
	byTenancy := map[int64][]models.RentPayment{}
	for _, rent := range rents {
		byTenancy[rent.TenancyID] = append(byTenancy[rent.TenancyID], rent)
	}

	today, grace := date.Today(ctx), services.From(ctx).RentGraceDays
	for _, tenancy := range tenancies {
		found[tenancy.UnitID] = append(found[tenancy.UnitID], present(ctx, tenancy, byTenancy[tenancy.ID], today, grace))
	}

	return found, nil
}

// Occupancies gives each unit its tenant today, or the next one to move in.
func Occupancies(ctx context.Context, unitIDs []int64) (map[int64]*Occupancy, error) {
	tenancies, err := tenanciesOf(ctx, unitIDs)
	found := map[int64]*Occupancy{}
	today := date.Today(ctx)
	for unitID, list := range tenancies {
		// Newest first, so the last one not yet over is the earliest still to come, or today's.
		for _, tenancy := range list {
			if tenancy.EndDate != nil && !tenancy.EndDate.After(today) {
				continue
			}
			found[unitID] = &Occupancy{
				TenancyID: tenancy.ID, TenantName: tenancy.TenantName, StartDate: tenancy.StartDate, EndDate: tenancy.EndDate,
				OwingKobo: tenancy.OwingKobo, OverdueKobo: tenancy.OverdueKobo,
			}
		}
	}

	return found, err
}

// Viewed finds the unit in the URL for its manager or either side of its deal. Anyone else gets a 404.
func Viewed(r *web.Request) (models.Unit, error) {
	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return unit, err
	}
	var deal *models.Deal
	if unit.DealID != nil {
		found, err := model.Find[models.Deal](r, *unit.DealID)
		if err != nil {
			return unit, err
		}
		deal = &found
	}

	return unit, auth.Authorize(r, policies.ViewUnit(&unit, deal))
}

// Show gives a unit with its tenants and their rent.
func Show(r *web.Request) *web.Response {
	unit, err := Viewed(r)
	if err != nil {
		return web.Fail(err)
	}

	return Detail(r, unit.ID, http.StatusOK)
}

// Detail answers with the unit, its tenants and their rent as they now stand.
func Detail(r *web.Request, id int64, status int) *web.Response {
	unit, err := model.Query[models.Unit]().With("property").Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	property := *unit.Property
	unit.Property = nil
	view, err := Present(r, property, unit)
	if err != nil {
		return web.Fail(err)
	}
	tenancies, err := tenanciesOf(r, []int64{unit.ID})
	if err != nil {
		return web.Fail(err)
	}
	if tenancies[unit.ID] == nil {
		tenancies[unit.ID] = []TenancyView{}
	}

	return web.JSON(UnitDetail{UnitView: view, Tenancies: tenancies[unit.ID], GraceDays: services.From(r).RentGraceDays}).WithStatus(status)
}
