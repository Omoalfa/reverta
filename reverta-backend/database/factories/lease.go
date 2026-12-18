package factories

import (
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Unit = factory.New(func(fake *factory.Faker) models.Unit {
	return models.Unit{
		Label:     fmt.Sprintf("Flat %d", fake.Number(1, 99)),
		UnitType:  pick(fake, []string{"2-bed flat", "3-bed flat", "Shop"}),
		RentKobo:  new(int64(fake.Number(15, 60)) * 100_000 * naira),
		RentCycle: models.RentPerYear,
	}
}).For("property", Property).For("manager", User)

// UnderDeal puts a unit on the deal's property, managed under that deal.
func UnderDeal(deal models.Deal) func(*factory.Faker, *models.Unit) {
	return func(_ *factory.Faker, unit *models.Unit) {
		unit.PropertyID = deal.PropertyID
		unit.DealID = &deal.ID
		unit.ManagerID = deal.DeveloperID
	}
}

// Labelled numbers units Flat 1, Flat 2... so several units on one property don't collide.
func Labelled(_ *factory.Faker, unit *models.Unit, i int) {
	unit.Label = fmt.Sprintf("Flat %d", i+1)
}

func ShortletUnit(fake *factory.Faker, unit *models.Unit) {
	unit.RentKobo = new(int64(fake.Number(30, 90)) * 1_000 * naira)
	unit.RentCycle = models.RentPerDay
}

var Tenancy = factory.New(func(fake *factory.Faker) models.Tenancy {
	return models.Tenancy{
		TenantName:  fake.Name(),
		TenantPhone: nigerianPhone(fake),
		RentKobo:    int64(fake.Number(15, 60)) * 100_000 * naira,
		RentCycle:   models.RentPerYear,
		StartDate:   date.Of(fake.Past(365 * 24 * time.Hour)),
	}
}).For("unit", Unit)

// ShortletStay books a stay of the given nights, charged per day, checking out on EndDate.
func ShortletStay(nights int) func(*factory.Faker, *models.Tenancy) {
	return func(fake *factory.Faker, tenancy *models.Tenancy) {
		tenancy.RentKobo = int64(fake.Number(30, 90)) * 1_000 * naira
		tenancy.RentCycle = models.RentPerDay
		tenancy.EndDate = new(tenancy.StartDate.AddDays(nights))
	}
}

var RentPayment = factory.New(func(fake *factory.Faker) models.RentPayment {
	start := date.Of(fake.Now())

	return models.RentPayment{
		PeriodStart:   start,
		PeriodEnd:     start.AddYears(1),
		AmountDueKobo: int64(fake.Number(15, 60)) * 100_000 * naira,
	}
}).For("tenancy", Tenancy)
