package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_14_071425_create_properties_table", Run: createPropertiesTable},
	{Name: "2026_12_14_071431_create_property_photos_table", Run: createPropertyPhotosTable},
	{Name: "2026_12_14_071437_create_property_documents_table", Run: createPropertyDocumentsTable},
	{Name: "2026_12_14_072543_create_proposals_table", Run: createProposalsTable},
	{Name: "2026_12_14_072922_create_deals_table", Run: createDealsTable},
	{Name: "2026_12_14_072927_create_milestones_table", Run: createMilestonesTable},
	{Name: "2026_12_14_093136_create_escrow_holds_table", Run: createEscrowHoldsTable},
	{Name: "2026_12_14_093142_create_escrow_entries_table", Run: createEscrowEntriesTable},
}
