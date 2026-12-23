package donations

// TODO 6.1 Sanad
// Keep unit tests here and use httptest for the handlers
// Put PostgreSQL tests behind the integration build tag in donations_integration_test.go
// Use my 1.7 helper for a fresh schema per test in ambulance_test
// Use synthetic data and follow README.md for the Docker test commands
//
// Mix open and closed requests and call the public list without a session
// Check that only open requests appear in items and total even with status=closed
// Make sure the response never includes created_by
// Test the admin list with no filter and with each status
// Check empty pages, tied timestamps, pagination limits and bad filters
// Check 401 without a session and 403 for officers and paramedics on every admin action

// TODO 6.2 Sanad
// Cover all eight blood groups and invalid groups
// Test trimming, length limits, phone formats and missing or blank fields
// Reject bad JSON and attempts to set status, created_by or created_at on create
// Check 201, open status, server timestamp and the signed in admin as creator
// Verify the audit actor, action and target and check rollback if the audit fails

// TODO 6.3 Sanad
// Edit one field as another admin and check the other fields and creator stay unchanged
// Reject empty patches, nulls, invalid statuses and attempts to change the creator
// Expect 400 for an invalid ID and 404 for a missing request
// Close a request and check it leaves the public list but stays in the admin list
// Verify the update audit and check failed edits leave the request and audit history unchanged
// Check that unauthorized writes never change the database
