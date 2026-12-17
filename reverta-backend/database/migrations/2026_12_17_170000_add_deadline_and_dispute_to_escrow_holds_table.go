package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDeadlineAndDisputeToEscrowHoldsTable(ctx context.Context) error {
	return schema.Alter(ctx, "escrow_holds", func(table *schema.Blueprint) {
		table.Timestamp("held_until").Nullable()
		table.Timestamp("disputed_at").Nullable()
	})
}
