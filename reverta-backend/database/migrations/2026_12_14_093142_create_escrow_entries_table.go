package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createEscrowEntriesTable(ctx context.Context) error {
	err := schema.Create(ctx, "escrow_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("escrow_hold_id").Constrained().RestrictOnDelete()
		table.String("type").Length(30)
		table.BigInteger("amount_kobo")
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Check("escrow_entries_amount_kobo_check", "amount_kobo > 0")
		table.Index("escrow_hold_id", "created_at")
	})
	if err != nil {
		return err
	}

	// The ledger is the record of every naira moved, so the database itself refuses to rewrite history...
	_, err = db.Exec(ctx, `create or replace function escrow_entries_append_only() returns trigger language plpgsql as $$
		begin
			raise exception 'escrow entries are append-only: % is not allowed', tg_op
				using errcode = 'restrict_violation';
		end
		$$`)
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `create trigger escrow_entries_append_only
		before update or delete on escrow_entries
		for each row execute function escrow_entries_append_only()`)

	return err
}
