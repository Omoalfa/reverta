package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// A proposal is now revised in place: version counts its revisions, and history keeps every version's terms and
// the notes between them. Existing proposals start at version 1 with the terms they have.
func addRevisionsToProposalsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "proposals", func(table *schema.Blueprint) {
		table.Integer("version").Default(1)
		table.JSONB("history").Default("[]")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `update proposals set history = jsonb_build_array(jsonb_build_object(
		'type', 'submitted',
		'version', 1,
		'at', to_char(created_at at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		'terms', jsonb_build_object(
			'lease_years', lease_years,
			'development_plan', development_plan,
			'units', units,
			'floors', floors,
			'construction_months', construction_months,
			'upfront_payment_kobo', upfront_payment_kobo,
			'owner_share_bps', owner_share_bps)))`)
	if err != nil {
		return err
	}

	// A proposal the owner wants changed is still open, so it also blocks a second one.
	_, err = db.Exec(ctx, `drop index proposals_one_pending_per_developer`)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `create unique index proposals_one_open_per_developer
		on proposals (property_id, developer_id) where status in ('pending', 'changes_requested')`)

	return err
}
