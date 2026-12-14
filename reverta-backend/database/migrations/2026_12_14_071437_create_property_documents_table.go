package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPropertyDocumentsTable(ctx context.Context) error {
	return schema.Create(ctx, "property_documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.Enum("type", "c_of_o", "survey", "deed", "other")
		table.String("path")
		table.String("original_name")
		table.String("mime").Length(100)
		table.BigInteger("size")
		table.Timestamps()
	})
}
