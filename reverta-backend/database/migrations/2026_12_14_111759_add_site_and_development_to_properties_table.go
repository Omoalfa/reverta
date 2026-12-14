package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Listings can be existing buildings as well as bare land. Rows from before this were all land for a new build.
func addSiteAndDevelopmentToPropertiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "properties", func(table *schema.Blueprint) {
		table.String("site_condition").Length(30).Default("bare_land")
		table.String("development_type").Length(30).Default("new_build")
		table.Text("existing_structure").Nullable()
	})
}
