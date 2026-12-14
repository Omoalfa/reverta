package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUnitsTable(ctx context.Context) error {
	return schema.Create(ctx, "units", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().RestrictOnDelete()
		table.ForeignID("deal_id").Nullable().Constrained().NullOnDelete()
		table.String("label").Length(50)
		table.String("unit_type").Length(50)
		table.BigInteger("rent_kobo")
		table.String("rent_cycle").Length(10)
		table.Timestamps()

		table.Unique("property_id", "label")
		table.Index("deal_id")
		table.Check("units_rent_kobo_check", "rent_kobo > 0")
	})
}
