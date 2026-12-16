package migrations

import (
	"context"

	"go.laravel.com/db"
)

// A deal now starts while its two sides settle the agreement, and may be cancelled before it binds them. A
// cancelled deal leaves its property free for another.
func addAgreementStageToDealsTable(ctx context.Context) error {
	for _, statement := range []string{
		`alter table deals alter column status set default 'agreement'`,
		`drop index deals_one_live_per_property`,
		`create unique index deals_one_live_per_property
			on deals (property_id) where status not in ('handed_over', 'cancelled')`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
