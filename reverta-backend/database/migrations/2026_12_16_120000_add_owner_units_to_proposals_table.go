package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// owner_units says which of a proposal's units go to the owner. Proposals from before this gave none, and the
// terms kept in their history say so too.
func addOwnerUnitsToProposalsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "proposals", func(table *schema.Blueprint) {
		table.JSONB("owner_units").Default("[]")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `update proposals set history = (
		select jsonb_agg(
			case when step -> 'terms' is null then step else jsonb_set(step, '{terms,owner_units}', '[]') end
			order by position)
		from jsonb_array_elements(history) with ordinality as steps(step, position))
		where jsonb_array_length(history) > 0`)

	return err
}
