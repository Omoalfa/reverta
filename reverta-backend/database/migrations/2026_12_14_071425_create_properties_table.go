package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPropertiesTable(ctx context.Context) error {
	return schema.Create(ctx, "properties", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_id").References("users").RestrictOnDelete()
		table.String("title")
		table.String("state").Length(50)
		table.String("city").Length(100)
		table.String("area").Length(100)
		table.Integer("plot_size_sqm")
		table.String("intended_use").Length(30)
		table.Text("description")
		table.Text("desired_terms").Nullable()
		table.String("title_status").Length(30).Default("pending")
		table.Text("title_note").Nullable()
		table.ForeignID("title_reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("title_reviewed_at").Nullable()
		table.String("status").Length(30).Default("listed")
		table.JSONB("photos").Default("[]")
		table.JSONB("documents").Default("[]")
		table.Timestamps()

		table.Check("properties_plot_size_sqm_check", "plot_size_sqm > 0")
		table.Index("status", "title_status", "state", "city")
	})
}
