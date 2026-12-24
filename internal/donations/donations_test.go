package donations

// TODO 6.1 Sanad
// Use httptest here and the integration tag in donations_integration_test.go
// Use synthetic data and my 1.7 helper for one schema per test in ambulance_test
//
// With mixed statuses verify anonymous items and totals exclude closed requests
// Try status=closed publicly and check created_by stays private
// Test admin filters, tied dates, empty pages, limits and invalid input
// Check 401 and 403 on every admin action and no unauthorized writes

// TODO 6.2 Sanad
// Cover all eight groups, invalid groups, trimming, lengths, blanks and phone formats
// Reject bad JSON and client supplied status, creator or timestamp
// Check 201, open status, timestamp, creator and audit actor, action and target
// Force audit failure and verify rollback

// TODO 6.3 Sanad
// Edit one field as another admin and verify omitted fields and creator stay unchanged
// Reject empty patches, nulls, invalid status and creator changes
// Check 400 vs 404 and verify closed requests remain visible only to admins
// Check the update audit and rollback of both records on failure
