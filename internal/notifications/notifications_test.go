package notifications

// TODO 7.1 Amjad
// Use the integration tag in notifications_integration_test.go
// Use testutil.NewDB(t) and synthetic data for each database test
// Check one row per active officer and none for inactive officers or other roles
// Cover zero officers and use distinct profile and user IDs
// Check only the assigned paramedic gets notified on assignment and cancellation
// Include a cancelled assignment where the vehicle now belongs to another paramedic
// Verify the report ID, exact fixed message, null read_at and creation time
// Verify rows persist on commit and disappear on rollback
// Check errors reach the caller and leave workflow integration tests to me in 9.1

// TODO 7.2 Amjad
// Use httptest here for both routes and check 401 without a session
// Test all three roles with mixed owners and read states
// Check exact response fields, nulls, filters, totals, tied dates and empty pages
// Reject invalid pagination, bad or repeated unread values and supplied owner IDs

// TODO 7.3 Amjad
// Check 400 for bad IDs and 404 for missing or unowned rows even for admins
// Confirm no other row changes and repeat reads keep the original timestamp
