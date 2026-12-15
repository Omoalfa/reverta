package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// A building can mix kinds of unit, so units becomes a list of {type, count}, and floors says how tall it is.
// Proposals from before this had one kind of unit and no height, so they count as a single floor.
func describeBuildingOnProposalsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "proposals", func(table *schema.Blueprint) {
		table.JSONB("units").Default("[]")
		table.Integer("floors").Default(1)
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `update proposals
		set units = jsonb_build_array(jsonb_build_object('type', unit_types, 'count', units_planned))`)
	if err != nil {
		return err
	}

	// Postgres drops units_planned's check along with the column. The defaults only served the old rows.
	_, err = db.Exec(ctx, `alter table proposals
		drop column units_planned,
		drop column unit_types,
		alter column units drop default,
		alter column floors drop default,
		add constraint proposals_units_check check (jsonb_typeof(units) = 'array' and jsonb_array_length(units) > 0),
		add constraint proposals_floors_check check (floors between 1 and 100)`)

	return err
}
