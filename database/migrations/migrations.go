package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "0001_01_01_000004_create_plans_table", Run: createPlansTable},
	{Name: "0001_01_01_000005_create_subscriptions_table", Run: createSubscriptionsTable},
	{Name: "0001_01_01_000006_create_encode_jobs_table", Run: createEncodeJobsTable},
	{Name: "0001_01_01_000007_create_api_keys_table", Run: createAPIKeysTable},
	{Name: "0001_01_01_000008_create_reseller_credits_table", Run: createResellerCreditsTable},
	{Name: "0001_01_01_000009_create_credit_transactions_table", Run: createCreditTransactionsTable},
	{Name: "0001_01_01_000010_create_license_keys_table", Run: createLicenseKeysTable},
	{Name: "0001_01_01_000011_add_phone_to_users_table", Run: addPhoneToUsersTable},
	{Name: "0001_01_01_000012_add_workspace_prefs_to_users_table", Run: addWorkspacePrefsToUsersTable},
}
