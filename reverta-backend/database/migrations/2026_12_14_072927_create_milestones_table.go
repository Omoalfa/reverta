package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMilestonesTable(ctx context.Context) error {
	return schema.Create(ctx, "milestones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deal_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("position")
		table.Date("due_date")
		table.String("status").Length(30).Default("pending")
		table.Text("note").Nullable()
		table.Text("return_note").Nullable()
		table.Timestamp("submitted_at").Nullable()
		table.Timestamp("approved_at").Nullable()
		table.JSONB("evidence").Default("[]")
		table.Timestamps()

		table.Unique("deal_id", "position")
	})
}
