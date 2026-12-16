package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Signing shows that both sides have done their due diligence, so an agreement keeps milestones only.
func dropChecksFromAgreementsTable(ctx context.Context) error {
	return schema.Alter(ctx, "agreements", func(table *schema.Blueprint) {
		table.DropColumn("checks")
	})
}
