package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("escrow_hold_id").Constrained().RestrictOnDelete()
		table.String("gateway").Length(30)
		table.String("reference").Length(64).Unique()
		table.BigInteger("amount_kobo")
		table.String("status").Length(30).Default("pending")
		table.Text("checkout_url").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()

		table.Check("payments_amount_kobo_check", "amount_kobo > 0")
		table.Index("escrow_hold_id", "status")
	})
}
