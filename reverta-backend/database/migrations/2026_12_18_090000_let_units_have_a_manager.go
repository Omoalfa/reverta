package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Whoever manages a unit lets it and collects its rent: the developer or the owner. A unit exists before it has an
// asking price, and its deal records where the two sides are on which units are the owner's.
func letUnitsHaveAManager(ctx context.Context) error {
	if err := schema.Alter(ctx, "units", func(table *schema.Blueprint) {
		table.ForeignID("manager_id").Nullable().References("users").RestrictOnDelete()
		table.String("unit_type").Length(100).Change()
		table.BigInteger("rent_kobo").Nullable().Change()
		table.Index("manager_id")
	}); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update units set manager_id = coalesce(
		(select developer_id from deals where deals.id = units.deal_id),
		(select owner_id from properties where properties.id = units.property_id))`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "alter table units alter column manager_id set not null"); err != nil {
		return err
	}

	return schema.Alter(ctx, "deals", func(table *schema.Blueprint) {
		table.Timestamp("layout_submitted_at").Nullable()
		table.Timestamp("layout_approved_at").Nullable()
		table.Text("layout_return_note").Nullable()
	})
}
