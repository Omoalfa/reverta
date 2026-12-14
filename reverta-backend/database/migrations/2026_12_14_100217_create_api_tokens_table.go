package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApiTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("token_hash").Length(64).Unique()
		table.String("name").Length(100)
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at")
		table.Timestamps()

		table.Index("user_id")
		table.Index("expires_at")
	})
}
