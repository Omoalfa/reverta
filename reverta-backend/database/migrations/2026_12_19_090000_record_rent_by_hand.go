package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A manager records the rent they collect by hand. Each period keeps the receipts that add up to what was paid.
func recordRentByHand(ctx context.Context) error {
	if err := schema.Alter(ctx, "tenancies", func(table *schema.Blueprint) {
		table.String("tenant_email").Nullable()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "rent_payments", func(table *schema.Blueprint) {
		table.JSONB("receipts").Default("[]")
	})
}
