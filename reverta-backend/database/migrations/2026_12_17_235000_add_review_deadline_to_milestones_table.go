package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addReviewDeadlineToMilestonesTable(ctx context.Context) error {
	return schema.Alter(ctx, "milestones", func(table *schema.Blueprint) {
		table.Timestamp("review_by").Nullable()
		table.Timestamp("reminded_at").Nullable()
		table.Boolean("auto_approved").Default(false)
		table.Index("status", "review_by")
	})
}
