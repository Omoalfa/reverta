package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/handlers/units"
	"app/models"
	"app/tests"
)

const naira = 100

func tenant(start date.Date, rentNaira int64, cycle string) row {
	return row{"tenant_name": "Ada Eze", "tenant_phone": "08031234567", "rent_kobo": rentNaira * naira, "rent_cycle": cycle, "start_date": start.String()}
}

func with(base row, extra row) row {
	merged := row{}
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range extra {
		merged[key] = value
	}
	return merged
}

func receiptsOf(period units.PeriodView) string {
	return fmt.Sprintf("/api/v1/rent/%d/receipts", period.ID)
}

func TestATenantIsLetAUnitAndPaysByHand(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, made, owner, developer := finishedBuilding(t, client, 0)
	flat := unitPath(made[0])
	today := date.Today(client.Context())
	start := today.AddMonths(-14)
	stranger := client.Create(factories.User)

	client.ActingAs(owner).PostJSON(flat+"/tenancies", tenant(start, 1_200_000, "year")).AssertNotFound()
	for _, bad := range []row{
		with(tenant(start, 1_200_000, "year"), row{"tenant_phone": "call me"}),
		with(tenant(start, 1_200_000, "year"), row{"tenant_email": "not an email"}),
		with(tenant(start, 1_200_000, "year"), row{"rent_kobo": 0}),
		tenant(today.AddYears(-11), 1_200_000, "year"),
		tenant(today.AddYears(2), 1_200_000, "year"),
		with(tenant(start, 1_200_000, "year"), row{"end_date": start.String()}),
		tenant(start, 30_000, "day"),
	} {
		client.ActingAs(developer).PostJSON(flat+"/tenancies", bad).AssertUnprocessable()
	}

	// A tenant who moved in 14 months ago owes for two years so far, and both are overdue.
	let := client.ActingAs(developer).PostJSON(flat+"/tenancies", tenant(start, 1_200_000, "year")).AssertCreated().JSON[units.UnitDetail]()
	tenancy := let.Tenancies[0]
	if len(tenancy.Periods) != 2 || tenancy.OwingKobo != 2_400_000*naira || tenancy.OverdueKobo != 2_400_000*naira {
		t.Fatalf("tenancy = %+v", tenancy)
	}
	older, newer := tenancy.Periods[1], tenancy.Periods[0]
	if older.PeriodStart != start || newer.PeriodStart != start.AddYears(1) || newer.Status != models.RentOverdue {
		t.Errorf("periods = %+v", tenancy.Periods)
	}

	// Rent comes in bits, never more than is due.
	paid := row{"amount_kobo": 700_000 * naira, "paid_on": start.String(), "method": "transfer"}
	client.ActingAs(owner).PostJSON(receiptsOf(older), paid).AssertNotFound()
	client.ActingAs(developer).PostJSON(receiptsOf(older), with(paid, row{"paid_on": today.AddDays(1).String()})).AssertUnprocessable()
	client.ActingAs(developer).PostJSON(receiptsOf(older), with(paid, row{"method": "cheque"})).AssertUnprocessable()
	client.ActingAs(developer).PostJSON(receiptsOf(older), paid).AssertCreated().AssertJSONPath("tenancies.0.periods.1.status", "overdue")
	client.ActingAs(developer).PostJSON(receiptsOf(older), paid).AssertStatus(409)
	client.ActingAs(developer).PostJSON(receiptsOf(older), with(paid, row{"amount_kobo": 500_000 * naira, "method": "cash", "note": "Balance"})).
		AssertCreated().
		AssertJSONPath("tenancies.0.periods.1.status", "paid").
		AssertJSONCount("tenancies.0.periods.1.receipts", 2).
		AssertJSONPath("tenancies.0.owing_kobo", float64(1_200_000*naira))

	// Both sides see the tenant, on the unit and on the deal. Nobody else does.
	client.ActingAs(owner).GetJSON(flat).AssertOK().AssertJSONPath("tenancies.0.tenant_name", "Ada Eze")
	client.ActingAs(&stranger).GetJSON(flat).AssertNotFound()
	client.ActingAs(owner).GetJSON(path).
		AssertJSONPath("units.0.tenant.tenant_name", "Ada Eze").
		AssertJSONPath("units.0.tenant.overdue_kobo", float64(1_200_000*naira)).
		AssertJSONPath("units.1.tenant", nil)
}

func TestAUnitHasOneTenantAtATime(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, made, _, developer := finishedBuilding(t, client, 0)
	flat := unitPath(made[0])
	today := date.Today(client.Context())
	client.ActingAs(developer)

	first := client.ActingAs(developer).PostJSON(flat+"/tenancies", tenant(today.AddMonths(-3), 100_000, "month")).AssertCreated().JSON[units.UnitDetail]().Tenancies[0]
	client.ActingAs(developer).PostJSON(flat+"/tenancies", tenant(today.AddMonths(6), 100_000, "month")).AssertStatus(409)

	// Once the first tenant gives notice, the next can move in on the day they leave.
	leaving := today.AddMonths(1)
	client.ActingAs(developer).PatchJSON(fmt.Sprintf("/api/v1/tenancies/%d", first.ID), row{"end_date": leaving.String()}).AssertOK()
	client.ActingAs(developer).PostJSON(flat+"/tenancies", tenant(leaving.AddDays(-1), 100_000, "month")).AssertStatus(409)
	next := client.ActingAs(developer).PostJSON(flat+"/tenancies", tenant(leaving, 120_000, "month")).AssertCreated().JSON[units.UnitDetail]()
	if len(next.Tenancies) != 2 || next.Tenancies[0].Periods[0].AmountDueKobo != 120_000*naira {
		t.Errorf("tenancies = %+v", next.Tenancies)
	}

	// The first can't stay on into the next tenant's time.
	client.ActingAs(developer).PatchJSON(fmt.Sprintf("/api/v1/tenancies/%d", first.ID), row{"end_date": nil}).AssertStatus(409)
}

func TestLeavingEarlyCutsTheLastPeriod(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, made, _, developer := finishedBuilding(t, client, 0)
	flat := unitPath(made[0])
	start := date.Today(client.Context()).AddDays(-10)
	tenancy := client.ActingAs(developer).PostJSON(flat+"/tenancies", tenant(start, 1_200_000, "year")).AssertCreated().JSON[units.UnitDetail]().Tenancies[0]
	at := fmt.Sprintf("/api/v1/tenancies/%d", tenancy.ID)

	client.ActingAs(developer).PatchJSON(at, row{"end_date": start.String()}).AssertUnprocessable()
	half := start.AddMonths(6)
	cut := client.ActingAs(developer).PatchJSON(at, row{"end_date": half.String()}).AssertOK().JSON[units.UnitDetail]().Tenancies[0].Periods[0]
	want := int64(1_200_000*naira) * int64(start.DaysUntil(half)) / int64(start.DaysUntil(start.AddYears(1)))
	if cut.PeriodEnd != half || cut.AmountDueKobo != want {
		t.Errorf("period = %v to %v for %d, want to %v for %d", cut.PeriodStart, cut.PeriodEnd, cut.AmountDueKobo, half, want)
	}

	// Rent recorded for the whole year stops the tenancy being cut short again. Staying on is fine.
	client.ActingAs(developer).PatchJSON(at, row{"end_date": nil}).AssertOK().AssertJSONPath("tenancies.0.periods.0.amount_due_kobo", float64(1_200_000*naira))
	full := client.ActingAs(developer).GetJSON(flat).JSON[units.UnitDetail]().Tenancies[0].Periods[0]
	client.ActingAs(developer).PostJSON(receiptsOf(full), row{"amount_kobo": 1_200_000 * naira, "paid_on": start.String(), "method": "transfer"}).AssertCreated()
	client.ActingAs(developer).PatchJSON(at, row{"end_date": half.String()}).AssertStatus(409)
}

func TestADailyLetIsOneStay(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, made, _, developer := finishedBuilding(t, client, 0)
	start := date.Today(client.Context()).AddDays(3)

	stay := client.ActingAs(developer).PostJSON(unitPath(made[2])+"/tenancies", with(tenant(start, 40_000, "day"), row{"end_date": start.AddDays(4).String()})).
		AssertCreated().JSON[units.UnitDetail]().Tenancies[0]
	if len(stay.Periods) != 1 || stay.Periods[0].AmountDueKobo != 160_000*naira || stay.Periods[0].Status != models.RentUpcoming || stay.OwingKobo != 0 {
		t.Errorf("stay = %+v", stay)
	}
}

func TestRentFallsDueAsTimeGoesBy(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, made, _, developer := finishedBuilding(t, client, 0)
	flat := unitPath(made[0])
	now := time.Now()
	start := date.Of(now).AddMonths(2)

	// A tenant who moves in later already has their first rent to pay.
	client.ActingAs(developer).PostJSON(flat+"/tenancies", tenant(start, 100_000, "month")).AssertCreated().AssertJSONCount("tenancies.0.periods", 1)
	charge := func(at time.Time) {
		t.Helper()
		client.TravelTo(at)
		for range 2 {
			if err := actions.ChargeRent(client.Context()); err != nil {
				t.Fatal(err)
			}
		}
	}
	charge(now.AddDate(0, 3, 0))
	client.ActingAs(developer).GetJSON(flat).AssertJSONCount("tenancies.0.periods", 2)
	// The next month shows within a month of falling due, so rent paid ahead can be recorded.
	charge(now.AddDate(0, 4, 5))
	client.ActingAs(developer).GetJSON(flat).AssertJSONCount("tenancies.0.periods", 4)
}

func TestAReceiptCanBeTakenOffTheSameDay(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, made, owner, developer := finishedBuilding(t, client, 0)
	flat := unitPath(made[0])
	today := date.Today(client.Context())
	period := client.ActingAs(developer).PostJSON(flat+"/tenancies", tenant(today, 100_000, "month")).AssertCreated().JSON[units.UnitDetail]().Tenancies[0].Periods[0]
	paid := row{"amount_kobo": 50_000 * naira, "paid_on": today.String(), "method": "cash"}

	receipts := client.ActingAs(developer).PostJSON(receiptsOf(period), paid).AssertCreated().
		JSON[units.UnitDetail]().Tenancies[0].Periods[0].Receipts.V
	mistake := receiptsOf(period) + "/" + receipts[0].ID
	client.ActingAs(owner).DeleteJSON(mistake).AssertNotFound()
	client.ActingAs(developer).DeleteJSON(receiptsOf(period) + "/nope").AssertNotFound()
	client.ActingAs(developer).DeleteJSON(mistake).AssertOK().AssertJSONCount("tenancies.0.periods.0.receipts", 0).AssertJSONPath("tenancies.0.periods.0.amount_paid_kobo", float64(0))

	kept := client.ActingAs(developer).PostJSON(receiptsOf(period), paid).AssertCreated().JSON[units.UnitDetail]().Tenancies[0].Periods[0].Receipts.V[0]
	client.TravelTo(time.Now().Add(25 * time.Hour))
	client.ActingAs(developer).DeleteJSON(receiptsOf(period) + "/" + kept.ID).AssertStatus(409)
}

func TestOnlyListedUnitsAreLet(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, made, _, developer := finishedBuilding(t, client, 1)

	client.ActingAs(developer).PostJSON(unitPath(made[2])+"/tenancies", tenant(date.Today(client.Context()), 100_000, "month")).AssertStatus(409)
}
