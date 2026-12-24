package reports

// TODO 4.1 Amjad
// Use httptest here and the integration tag in reports_integration_test.go
// Use synthetic data and my 1.7 helper for one schema per test in ambulance_test
//
// Cover both sources, zero, bounds, missing and null coordinates, nonfinite values and negative accuracy
// Test trimming, lengths, bad categories, phones, sources and malformed or extra JSON
// Check 201, exact Receipt fields and unique UUIDs
// Reject client references and test missing and duplicate references in PostgreSQL
// Verify one pending report, location and anonymous history entry
// Force location or history failure and check full rollback

// TODO 4.2 Amjad
// Check anonymous tracking keys and current status after a change
// Test malformed and unknown UUIDs, redacted errors and 429 with my middleware

// TODO 4.3 Amjad
// Check 401, 403, individual and combined filters, tied dates, order, totals and empty pages
// Reject bad filters, limits and IDs
// Verify history order and detail with and without review or assignment
// Use distinct user and profile IDs and check own active access
// Expect 404 for another paramedic's report and after release or reassignment

// TODO 4.4 Amjad
// Cover confirmed and corrected categories, invalid priority, 403 for admins and paramedics
// Expect 409 outside pending and only one success when two officers race using channels
// Verify reviewer, times, history and audit actor, action and target
// Check rollback on audit failure

// TODO 4.5 Amjad
// Test pending and reviewed cancellation by officers and admins and deny paramedics
// Preserve assessment and check one history entry and audit event
// Reject repeated cancellation and cancellation after departure without changing any rows
// Leave assigned cases untouched until I integrate and test them in 5.5
