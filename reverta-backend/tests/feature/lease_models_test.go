package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUnitUnderADealLoadsItsTenanciesAndRent(t *testing.T) {
	client := tests.New(t)
	deal := createDeal(client)
	unit := client.Create(factories.Unit.State(factories.UnderDeal(deal)))
	tenancy := client.Create(factories.Tenancy.For("unit", unit))
	client.CreateMany(3, factories.RentPayment.For("tenancy", tenancy).Sequence(func(_ *factory.Faker, r *models.RentPayment, i int) {
		r.PeriodStart = r.PeriodStart.AddYears(-i)
		r.PeriodEnd = r.PeriodStart.AddYears(1)
	}))

	loaded, err := model.Query[models.Unit]().With("deal", "tenancies.rent_payments").Find(client.Context(), unit.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Deal == nil || loaded.Deal.ID != deal.ID || loaded.PropertyID != deal.PropertyID {
		t.Errorf("unit should sit on the deal's property under deal %d, got %+v", deal.ID, loaded)
	}
	if len(loaded.Tenancies) != 1 || len(loaded.Tenancies[0].RentPayments) != 3 {
		t.Errorf("want one tenancy with three years of rent, got %+v", loaded.Tenancies)
	}
}

func TestShortletStayIsChargedPerDayAndChecksOut(t *testing.T) {
	client := tests.New(t)
	unit := client.Create(factories.Unit.State(factories.ShortletUnit))
	stay := client.Create(factories.Tenancy.For("unit", unit).State(factories.ShortletStay(3)))

	loaded, err := model.Query[models.Tenancy]().Find(client.Context(), stay.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.RentCycle != models.RentPerDay {
		t.Errorf("rent cycle = %s, want %s", loaded.RentCycle, models.RentPerDay)
	}
	if loaded.EndDate == nil || *loaded.EndDate != loaded.StartDate.AddDays(3) {
		t.Errorf("a 3-night stay starting %v should check out 3 days later, got %v", loaded.StartDate, loaded.EndDate)
	}
}

func TestRentStatus(t *testing.T) {
	march15 := date.Date{Year: 2026, Month: time.March, Day: 15}
	const due = 1_500_000_00

	cases := []struct {
		name  string
		paid  int64
		today date.Date
		want  models.RentStatus
	}{
		{"paid in full", due, march15, models.RentPaid},
		{"nothing paid on the last grace day", 0, march15.AddDays(5), models.RentUpcoming},
		{"nothing paid after grace", 0, march15.AddDays(6), models.RentOverdue},
		{"part paid within grace", 500_000_00, march15.AddDays(2), models.RentPartial},
		{"part paid after grace", 500_000_00, march15.AddDays(30), models.RentOverdue},
		{"period not started yet", 0, march15.AddDays(-10), models.RentUpcoming},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rent := models.RentPayment{
				PeriodStart:    march15,
				PeriodEnd:      march15.AddYears(1),
				AmountDueKobo:  due,
				AmountPaidKobo: c.paid,
			}

			if got := rent.Status(c.today, 5); got != c.want {
				t.Errorf("status = %s, want %s", got, c.want)
			}
		})
	}
}

func TestRentPaidCannotExceedWhatIsDue(t *testing.T) {
	client := tests.New(t)
	rent := factories.RentPayment.Make(client.Context(), func(r *models.RentPayment) {
		r.AmountPaidKobo = r.AmountDueKobo + 1
	})

	err := model.Create(client.Context(), &rent)
	if db.FailureOf(err) != db.CheckViolation {
		t.Fatalf("over-payment: got %v, want a check violation", err)
	}
}

func TestRentPeriodMustEndAfterItStarts(t *testing.T) {
	client := tests.New(t)
	rent := factories.RentPayment.Make(client.Context(), func(r *models.RentPayment) {
		r.PeriodEnd = r.PeriodStart
	})

	err := model.Create(client.Context(), &rent)
	if db.FailureOf(err) != db.CheckViolation {
		t.Fatalf("empty period: got %v, want a check violation", err)
	}
}

func TestOneRentRecordPerTenancyPerPeriod(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.RentPayment)

	second := factories.RentPayment.Make(client.Context(), func(r *models.RentPayment) {
		r.TenancyID = first.TenancyID
		r.PeriodStart = first.PeriodStart
		r.PeriodEnd = first.PeriodEnd
	})

	err := model.Create(client.Context(), &second)
	if db.FailureOf(err) != db.UniqueViolation {
		t.Fatalf("second record for one period: got %v, want a unique violation", err)
	}
}

func TestUnitLabelsAreUniquePerProperty(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.Unit)

	second := factories.Unit.Make(client.Context(), func(u *models.Unit) {
		u.PropertyID = first.PropertyID
		u.Label = first.Label
	})

	err := model.Create(client.Context(), &second)
	if db.FailureOf(err) != db.UniqueViolation {
		t.Fatalf("duplicate unit label: got %v, want a unique violation", err)
	}
}
