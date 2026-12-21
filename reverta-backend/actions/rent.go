package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrNotListed      = errors.New("the unit isn't listed yet")
	ErrTenancyOverlap = errors.New("the unit is let to someone else then")
	ErrRentAfterEnd   = errors.New("more rent was recorded than the shorter tenancy is due")
	ErrOverpaid       = errors.New("more than is still due")
	ErrReceiptSettled = errors.New("the receipt is too old to take off")
	ErrNoReceipt      = errors.New("no such receipt")
)

// RentLeadDays is how early a period shows, so rent paid ahead of time can be recorded.
const RentLeadDays = 30

// ReceiptUndoHours is how long a receipt can still be taken off, in case it was recorded by mistake.
const ReceiptUndoHours = 24

// StartTenancy lets a unit to a tenant and opens their rent periods so far.
func StartTenancy(ctx context.Context, unit models.Unit, tenancy *models.Tenancy) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		unit, err := model.Query[models.Unit]().LockForUpdate().Find(ctx, unit.ID)
		if err != nil {
			return err
		}
		if unit.ListedAt == nil {
			return ErrNotListed
		}
		tenancy.UnitID = unit.ID
		if err := checkFree(ctx, *tenancy); err != nil {
			return err
		}
		if err := model.Create(ctx, tenancy); err != nil {
			return err
		}

		return charge(ctx, *tenancy)
	})
}

// SetTenancyEnd ends a tenancy early, extends it, or leaves it open. Periods that no longer fall in it go, as long as no rent
// was recorded for them, and a last period cut short costs less.
func SetTenancyEnd(ctx context.Context, tenancy models.Tenancy, end *date.Date) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Unit]().LockForUpdate().Find(ctx, tenancy.UnitID); err != nil {
			return err
		}
		tenancy, err := model.Query[models.Tenancy]().LockForUpdate().Find(ctx, tenancy.ID)
		if err != nil {
			return err
		}
		tenancy.EndDate = end
		if err := checkFree(ctx, tenancy); err != nil {
			return err
		}

		periods := map[date.Date]models.RentPeriod{}
		for i := 0; ; i++ {
			period, ok := tenancy.Period(i)
			if !ok || i > maxPeriods {
				break
			}
			periods[period.Start] = period
		}
		existing, err := model.Query[models.RentPayment]().WhereEq("tenancy_id", tenancy.ID).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		for _, rent := range existing {
			period, kept := periods[rent.PeriodStart]
			if !kept || rent.AmountPaidKobo > period.DueKobo {
				if rent.AmountPaidKobo > 0 {
					return ErrRentAfterEnd
				}
				if _, err := model.Query[models.RentPayment]().WhereEq("id", rent.ID).Delete(ctx); err != nil {
					return err
				}
				continue
			}
			rent.PeriodEnd, rent.AmountDueKobo = period.End, period.DueKobo
			if err := model.Save(ctx, &rent); err != nil {
				return err
			}
		}
		if err := model.Save(ctx, &tenancy); err != nil {
			return err
		}

		return charge(ctx, tenancy)
	})
}

// checkFree refuses a tenancy that overlaps another on the same unit.
func checkFree(ctx context.Context, tenancy models.Tenancy) error {
	query := model.Query[models.Tenancy]().
		WhereEq("unit_id", tenancy.UnitID).
		Where("id", "<>", tenancy.ID).
		WhereRaw("(end_date is null or end_date > ?)", tenancy.StartDate)
	if tenancy.EndDate != nil {
		query = query.WhereLt("start_date", *tenancy.EndDate)
	}
	taken, err := query.Count(ctx)
	if err == nil && taken > 0 {
		err = ErrTenancyOverlap
	}

	return err
}

const maxPeriods = 5000

// charge opens every period that has started, or starts within RentLeadDays, and always the first one, since rent is often paid
// before the tenant moves in. It's safe to repeat. The caller holds the tenancy.
func charge(ctx context.Context, tenancy models.Tenancy) error {
	existing, err := model.Query[models.RentPayment]().WhereEq("tenancy_id", tenancy.ID).Get(ctx)
	if err != nil {
		return err
	}
	opened := map[date.Date]bool{}
	for _, rent := range existing {
		opened[rent.PeriodStart] = true
	}

	horizon := date.Today(ctx).AddDays(RentLeadDays)
	fresh := []models.RentPayment{}
	for i := 0; i < maxPeriods; i++ {
		period, ok := tenancy.Period(i)
		if !ok || i > 0 && period.Start.After(horizon) {
			break
		}
		if !opened[period.Start] {
			fresh = append(fresh, models.RentPayment{TenancyID: tenancy.ID, PeriodStart: period.Start, PeriodEnd: period.End, AmountDueKobo: period.DueKobo})
		}
	}
	if len(fresh) == 0 {
		return nil
	}

	return model.CreateMany(ctx, fresh)
}

// ChargeRent opens the periods that have come round. The scheduler runs it every day, and it's safe to repeat.
func ChargeRent(ctx context.Context) error {
	running, err := model.Query[models.Tenancy]().WhereRaw("(end_date is null or end_date > ?)", date.Today(ctx)).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	// One that fails doesn't hold up the rest.
	var failed []error
	for _, tenancy := range running {
		failed = append(failed, db.Transaction(ctx, func(ctx context.Context) error {
			tenancy, err := model.Query[models.Tenancy]().LockForUpdate().Find(ctx, tenancy.ID)
			if err != nil {
				return err
			}
			return charge(ctx, tenancy)
		}))
	}

	return errors.Join(failed...)
}

// RecordRent adds money the manager collected to a period. It can't take the period past what is due.
func RecordRent(ctx context.Context, rent models.RentPayment, receipt models.Receipt) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		rent, err := model.Query[models.RentPayment]().LockForUpdate().Find(ctx, rent.ID)
		if err != nil {
			return err
		}
		if receipt.AmountKobo > rent.AmountDueKobo-rent.AmountPaidKobo {
			return ErrOverpaid
		}

		id := make([]byte, 8)
		_, _ = rand.Read(id)
		receipt.ID = hex.EncodeToString(id)
		receipt.RecordedAt = date.Now(ctx)
		rent.Receipts.V = append(rent.Receipts.V, receipt)
		rent.AmountPaidKobo += receipt.AmountKobo
		if rent.AmountPaidKobo == rent.AmountDueKobo {
			rent.PaidAt = &receipt.RecordedAt
		}

		return model.Save(ctx, &rent)
	})
}

// RemoveReceipt takes off a receipt recorded by mistake, within ReceiptUndoHours. After that it stands, since the owner's share
// is worked out from it.
func RemoveReceipt(ctx context.Context, rent models.RentPayment, receiptID string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		rent, err := model.Query[models.RentPayment]().LockForUpdate().Find(ctx, rent.ID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(rent.Receipts.V, func(receipt models.Receipt) bool { return receipt.ID == receiptID })
		if i < 0 {
			return ErrNoReceipt
		}
		receipt := rent.Receipts.V[i]
		if date.Now(ctx).Sub(receipt.RecordedAt) > ReceiptUndoHours*time.Hour {
			return ErrReceiptSettled
		}

		rent.Receipts.V = slices.Delete(rent.Receipts.V, i, i+1)
		rent.AmountPaidKobo -= receipt.AmountKobo
		rent.PaidAt = nil

		return model.Save(ctx, &rent)
	})
}
