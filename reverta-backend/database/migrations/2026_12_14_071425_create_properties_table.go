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
		table.Enum("intended_use", "residential", "commercial", "mixed_use", "industrial")
		table.Text("description")
		table.Text("desired_terms").Nullable()
		table.Enum("title_status", "pending", "verified", "rejected").Default("pending")
		table.Text("title_note").Nullable()
		table.ForeignID("title_reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("title_reviewed_at").Nullable()
		table.Enum("status", "listed", "in_deal", "developed", "handed_back").Default("listed")
		table.Timestamps()

		table.Check("properties_plot_size_sqm_check", "plot_size_sqm > 0")
		table.Index("status", "title_status", "state", "city")
	})
}
