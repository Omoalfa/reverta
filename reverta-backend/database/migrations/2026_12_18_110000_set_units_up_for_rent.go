package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// The platform creates the units when construction ends, and their managers then set them up for rent. A unit with no
// facilities of its own has those of its building.
func setUnitsUpForRent(ctx context.Context) error {
	if err := schema.Alter(ctx, "units", func(table *schema.Blueprint) {
		table.String("label").Length(120).Change()
		table.Boolean("for_owner").Default(false)
		table.Text("description").Nullable()
		table.JSONB("facilities").Nullable()
		table.JSONB("photos").Default("[]")
		table.JSONB("videos").Default("[]")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "properties", func(table *schema.Blueprint) {
		table.JSONB("unit_facilities").Default("[]")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "deals", func(table *schema.Blueprint) {
		table.RenameColumn("layout_submitted_at", "owner_units_submitted_at")
		table.RenameColumn("layout_approved_at", "owner_units_approved_at")
		table.RenameColumn("layout_return_note", "owner_units_return_note")
	}); err != nil {
		return err
	}

	// Buildings that were finished before this get their units now.
	if _, err := db.Exec(ctx, `insert into units (property_id, deal_id, manager_id, label, unit_type, rent_cycle, created_at, updated_at)
		select deals.property_id, deals.id, deals.developer_id, trim(kind.value->>'type') || ' ' || n, trim(kind.value->>'type'), 'year', now(), now()
		from deals
		join proposals on proposals.id = deals.proposal_id
		cross join jsonb_array_elements(proposals.units) with ordinality as kind(value, position)
		cross join generate_series(1, (kind.value->>'count')::int) as n
		where deals.status = 'leasing' and not exists (select 1 from units where units.deal_id = deals.id)
		order by deals.id, kind.position, n`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `update deals set owner_units_approved_at = now()
		from proposals where proposals.id = deals.proposal_id and deals.status = 'leasing' and proposals.owner_units = '[]'::jsonb`)

	return err
}
