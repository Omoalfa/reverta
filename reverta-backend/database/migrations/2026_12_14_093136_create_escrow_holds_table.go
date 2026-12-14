package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createEscrowHoldsTable(ctx context.Context) error {
	err := schema.Create(ctx, "escrow_holds", func(table *schema.Blueprint) {
		table.ID()
		table.Morphs("subject")
		table.String("purpose").Length(30)
		table.ForeignID("payer_id").References("users").RestrictOnDelete()
		table.ForeignID("payee_id").References("users").RestrictOnDelete()
		table.BigInteger("amount_kobo")
		table.String("status").Length(30).Default("awaiting_deposit")
		table.Timestamp("payer_confirmed_at").Nullable()
		table.Timestamp("payee_confirmed_at").Nullable()
		table.Timestamp("released_at").Nullable()
		table.Timestamps()

		table.Check("escrow_holds_amount_kobo_check", "amount_kobo > 0")
		table.Check("escrow_holds_parties_check", "payer_id <> payee_id")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `create unique index escrow_holds_one_upfront_per_subject
		on escrow_holds (subject_type, subject_id) where purpose = 'upfront_payment'`)

	return err
}
