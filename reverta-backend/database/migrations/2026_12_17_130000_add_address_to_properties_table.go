package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Listings from before this have no street address until their owner adds one.
func addAddressToPropertiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "properties", func(table *schema.Blueprint) {
		table.String("address").Nullable()
	})
}
