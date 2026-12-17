package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createWalletsTables(ctx context.Context) error {
	err := schema.Create(ctx, "wallets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Unique().Constrained().RestrictOnDelete()
		table.String("name").Length(30).Nullable().Unique()
		table.Timestamps()

		table.Check("wallets_holder_check", "(user_id is null) <> (name is null)")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "wallet_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("wallet_id").Constrained().RestrictOnDelete()
		table.String("type").Length(30)
		table.BigInteger("amount_kobo")
		table.ForeignID("payment_id").Nullable().Unique().Constrained().RestrictOnDelete()
		table.ForeignID("escrow_hold_id").Nullable().Constrained().RestrictOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Check("wallet_entries_amount_kobo_check", "amount_kobo <> 0")
		table.Unique("wallet_id", "type", "escrow_hold_id")
		table.Index("wallet_id", "created_at")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `create or replace function wallet_entries_append_only() returns trigger language plpgsql as $$
		begin
			raise exception 'wallet entries are append-only: % is not allowed', tg_op
				using errcode = 'restrict_violation';
		end
		$$`)
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `create trigger wallet_entries_append_only
		before update or delete on wallet_entries
		for each row execute function wallet_entries_append_only()`)

	return err
}
