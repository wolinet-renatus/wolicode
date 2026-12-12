// Author: Renatus Bernardo, Wolinet AI
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_11_000001_create_core_platform_tables", Run: createCorePlatformTables},
	{Name: "2026_12_11_000002_create_projects_and_builds_tables", Run: createProjectsAndBuildsTables},
	{Name: "2026_12_11_000003_create_billing_and_referrals_tables", Run: createBillingAndReferralsTables},
	{Name: "2026_12_11_000004_create_landing_and_compliance_tables", Run: createLandingAndComplianceTables},
}
