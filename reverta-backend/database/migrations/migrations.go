package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_14_071425_create_properties_table", Run: createPropertiesTable},
	{Name: "2026_12_14_072543_create_proposals_table", Run: createProposalsTable},
	{Name: "2026_12_14_072922_create_deals_table", Run: createDealsTable},
	{Name: "2026_12_14_072927_create_milestones_table", Run: createMilestonesTable},
	{Name: "2026_12_14_093136_create_escrow_holds_table", Run: createEscrowHoldsTable},
	{Name: "2026_12_14_093142_create_escrow_entries_table", Run: createEscrowEntriesTable},
	{Name: "2026_12_14_094315_create_activity_logs_table", Run: createActivityLogsTable},
	{Name: "2026_12_14_095247_create_units_table", Run: createUnitsTable},
	{Name: "2026_12_14_095253_create_tenancies_table", Run: createTenanciesTable},
	{Name: "2026_12_14_095300_create_rent_payments_table", Run: createRentPaymentsTable},
	{Name: "2026_12_14_100217_create_api_tokens_table", Run: createApiTokensTable},
	{Name: "2026_12_14_100223_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_14_111759_add_site_and_development_to_properties_table", Run: addSiteAndDevelopmentToPropertiesTable},
	{Name: "2026_12_15_162056_describe_building_on_proposals_table", Run: describeBuildingOnProposalsTable},
	{Name: "2026_12_15_190500_add_revisions_to_proposals_table", Run: addRevisionsToProposalsTable},
	{Name: "2026_12_16_120000_add_owner_units_to_proposals_table", Run: addOwnerUnitsToProposalsTable},
	{Name: "2026_12_16_150000_add_agreement_stage_to_deals_table", Run: addAgreementStageToDealsTable},
	{Name: "2026_12_17_090000_create_agreements_table", Run: createAgreementsTable},
	{Name: "2026_12_17_110000_drop_checks_from_agreements_table", Run: dropChecksFromAgreementsTable},
	{Name: "2026_12_17_130000_add_address_to_properties_table", Run: addAddressToPropertiesTable},
	{Name: "2026_12_17_150000_create_payments_table", Run: createPaymentsTable},
	{Name: "2026_12_17_170000_add_deadline_and_dispute_to_escrow_holds_table", Run: addDeadlineAndDisputeToEscrowHoldsTable},
	{Name: "2026_12_17_190000_create_wallets_tables", Run: createWalletsTables},
	{Name: "2026_12_17_210000_track_disputes_on_payments_table", Run: trackDisputesOnPaymentsTable},
}
