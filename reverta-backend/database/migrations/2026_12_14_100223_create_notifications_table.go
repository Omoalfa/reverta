package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type").Length(50)
		table.String("message")
		table.String("link").Nullable()
		table.Timestamp("read_at").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("user_id", "read_at")
		table.Index("user_id", "created_at")
	})
}
