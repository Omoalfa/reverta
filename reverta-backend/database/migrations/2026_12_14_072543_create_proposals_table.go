package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createProposalsTable(ctx context.Context) error {
	err := schema.Create(ctx, "proposals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().RestrictOnDelete()
		table.ForeignID("developer_id").References("users").RestrictOnDelete()
		table.Integer("lease_years")
		table.Text("development_plan")
		table.Integer("units_planned")
		table.String("unit_types")
		table.Integer("construction_months")
		table.BigInteger("upfront_payment_kobo")
		table.Integer("owner_share_bps")
		table.BigInteger("escrow_commitment_kobo")
		table.Enum("status", "pending", "accepted", "rejected", "withdrawn").Default("pending")
		table.Text("reject_reason").Nullable()
		table.Timestamps()

		table.Check("proposals_lease_years_check", "lease_years between 1 and 99")
		table.Check("proposals_units_planned_check", "units_planned > 0")
		table.Check("proposals_construction_months_check", "construction_months > 0")
		table.Check("proposals_upfront_payment_kobo_check", "upfront_payment_kobo >= 0")
		table.Check("proposals_owner_share_bps_check", "owner_share_bps between 0 and 10000")
		table.Check("proposals_escrow_commitment_kobo_check", "escrow_commitment_kobo > 0")
		table.Index("developer_id", "status")
	})
	if err != nil {
		return err
	}

	// One active proposal per developer per property (PP-2); withdrawn or rejected ones don't count...
	_, err = db.Exec(ctx, `create unique index proposals_one_pending_per_developer
		on proposals (property_id, developer_id) where status = 'pending'`)

	return err
}
