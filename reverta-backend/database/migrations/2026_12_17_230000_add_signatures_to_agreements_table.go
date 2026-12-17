package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSignaturesToAgreementsTable(ctx context.Context) error {
	return schema.Alter(ctx, "agreements", func(table *schema.Blueprint) {
		table.Timestamp("owner_signed_at").Nullable()
		table.Timestamp("developer_signed_at").Nullable()
	})
}
