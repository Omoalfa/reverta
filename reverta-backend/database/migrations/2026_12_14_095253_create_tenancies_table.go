package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTenanciesTable(ctx context.Context) error {
	return schema.Create(ctx, "tenancies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.String("tenant_name")
		table.String("tenant_phone").Length(20)
		table.BigInteger("rent_kobo")
		table.String("rent_cycle").Length(10)
		table.Date("start_date")
		table.Date("end_date").Nullable()
		table.Timestamps()

		table.Index("unit_id", "start_date")
		table.Check("tenancies_rent_kobo_check", "rent_kobo > 0")
		table.Check("tenancies_dates_check", "end_date is null or end_date > start_date")
	})
}
