package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func trackDisputesOnPaymentsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.Timestamp("disputed_at").Nullable()
		table.Timestamp("dispute_resolved_at").Nullable()
		table.Timestamp("dispute_closed_at").Nullable()
	})
	if err != nil {
		return err
	}

	// A hold can be paid again after a bank takes the first payment back, which makes a second deposit.
	return schema.Alter(ctx, "wallet_entries", func(table *schema.Blueprint) {
		table.DropUnique("wallet_entries_wallet_id_type_escrow_hold_id_unique")
		table.Index("escrow_hold_id")
	})
}
