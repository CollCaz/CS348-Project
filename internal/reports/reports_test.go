package reports

// TODO 4.1 Amjad
// Put unit tests here and use httptest for handlers
// Keep PostgreSQL tests behind the integration build tag in reports_integration_test.go
// Use my 1.7 helper for a fresh schema per test in ambulance_test
// Use synthetic data and follow README.md for the Docker commands
//
// Test both location sources, zero coordinates and the limits
// Reject missing or null coordinates, nonfinite values, bad ranges and negative accuracy
// Cover trimming, length limits, invalid phone, category, source and malformed or extra JSON
// Check 201 and the exact Receipt fields with a different valid UUID for each submission
// Reject client supplied references and test missing and duplicate references at the database
// Check one pending report, one location and one history entry with no actor
// Force a location or history failure and check the entire submission rolls back

// TODO 4.2 Amjad
// Check tracking without a session and compare the exact response keys with model.go
// Verify the current report status after an update and test malformed and unknown UUIDs
// Check errors never repeat sensitive input and cover 429 once my middleware is ready

// TODO 4.3 Amjad
// Check 401 without a session and 403 for a role that can't use the endpoint
// Test each filter, combined filters, ordering, tied dates, totals and empty pages
// Reject invalid filters, page limits and path IDs
// Check detail with and without assessment and assignment and verify history order
// Give the paramedic different user and profile IDs and check own active access
// Expect 404 for another paramedic's report and after release or reassignment

// TODO 4.4 Amjad
// Check both confirming and correcting a category and reject invalid priorities
// Expect 403 for admins and paramedics and 409 for any report no longer pending
// Race two officers using channels and check only one review commits
// Verify the reviewer, timestamps, history and audit actor, action and target
// Force an audit failure and check the report and history roll back together

// TODO 4.5 Amjad
// Check officer and admin cancellation from pending and reviewed and deny paramedics
// Preserve the assessment if present and verify one new history entry and audit event
// Reject repeated cancellation and cancellation after departure without changing any rows
// Leave assigned reports untouched in 4.5 and I'll test their cancellation in 5.5
