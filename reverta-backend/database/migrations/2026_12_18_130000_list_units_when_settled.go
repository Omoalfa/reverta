package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// The owner has limited time to answer about their units, and every unit is listed for rent once that is settled.
func listUnitsWhenSettled(ctx context.Context) error {
	if err := schema.Alter(ctx, "deals", func(table *schema.Blueprint) {
		table.Timestamp("owner_units_review_by").Nullable()
		table.Timestamp("owner_units_reminded_at").Nullable()
		table.Boolean("owner_units_auto_approved").Default(false)
		table.Index("owner_units_review_by")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "units", func(table *schema.Blueprint) {
		table.Timestamp("listed_at").Nullable()
	}); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `update units set listed_at = deals.owner_units_approved_at from deals where deals.id = units.deal_id`)

	return err
}
