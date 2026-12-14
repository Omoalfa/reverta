package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createActivityLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "activity_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deal_id").Constrained().CascadeOnDelete()
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.String("action").Length(50)
		table.JSONB("detail").Default("{}")
		table.Timestamp("created_at").UseCurrent()

		table.Index("deal_id", "created_at")
	})
}
