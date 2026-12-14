package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createDealsTable(ctx context.Context) error {
	err := schema.Create(ctx, "deals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("proposal_id").Unique().Constrained().RestrictOnDelete()
		table.ForeignID("property_id").Constrained().RestrictOnDelete()
		table.ForeignID("owner_id").References("users").RestrictOnDelete()
		table.ForeignID("developer_id").References("users").RestrictOnDelete()
		table.String("status").Length(30).Default("active")
		table.Date("lease_start").Nullable()
		table.Date("lease_end").Nullable()
		table.Timestamp("handed_over_at").Nullable()
		table.JSONB("documents").Default("[]")
		table.Timestamps()

		table.Check("deals_lease_dates_check", "lease_end is null or lease_end > lease_start")
		table.Index("owner_id", "status")
		table.Index("developer_id", "status")
	})
	if err != nil {
		return err
	}

	// A property can be in only one live deal; it may start a new one after handover...
	_, err = db.Exec(ctx, `create unique index deals_one_live_per_property
		on deals (property_id) where status <> 'handed_over'`)

	return err
}
