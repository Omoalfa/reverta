package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAgreementsTable(ctx context.Context) error {
	return schema.Create(ctx, "agreements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deal_id").Unique().Constrained().CascadeOnDelete()
		table.Date("commencement_date").Nullable()
		table.JSONB("milestones")
		table.JSONB("responsibilities")
		table.JSONB("checks").Default("[]")
		table.Integer("version").Default(1)
		table.JSONB("history").Default("[]")
		table.Timestamp("owner_agreed_at").Nullable()
		table.Timestamp("developer_agreed_at").Nullable()
		table.Timestamps()
	})
}
