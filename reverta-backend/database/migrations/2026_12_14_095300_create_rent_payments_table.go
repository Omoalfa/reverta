package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRentPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "rent_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenancy_id").Constrained().RestrictOnDelete()
		table.Date("period_start")
		table.Date("period_end")
		table.BigInteger("amount_due_kobo")
		table.BigInteger("amount_paid_kobo").Default(0)
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()

		table.Unique("tenancy_id", "period_start")
		table.Check("rent_payments_period_check", "period_end > period_start")
		table.Check("rent_payments_amount_due_kobo_check", "amount_due_kobo > 0")
		table.Check("rent_payments_amount_paid_kobo_check", "amount_paid_kobo between 0 and amount_due_kobo")
	})
}
