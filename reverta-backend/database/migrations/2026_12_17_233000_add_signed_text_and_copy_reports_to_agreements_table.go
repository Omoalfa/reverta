package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSignedTextAndCopyReportsToAgreementsTable(ctx context.Context) error {
	return schema.Alter(ctx, "agreements", func(table *schema.Blueprint) {
		table.JSONB("signed_text").Nullable()
		table.Timestamp("copy_reported_at").Nullable()
		table.Text("copy_problem").Nullable()
	})
}
