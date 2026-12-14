package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPropertyPhotosTable(ctx context.Context) error {
	return schema.Create(ctx, "property_photos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("path")
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Index("property_id", "position")
	})
}
