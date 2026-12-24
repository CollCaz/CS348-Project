package ambulances

// TODO 3.3 Sanad
// Use httptest here and the integration tag in ambulances_integration_test.go
// Use synthetic data and my 1.7 helper for one schema per test in ambulance_test
//
// Test trimming, leading zeros, blanks, limits and both statuses
// Cover role access, 401, 403, bad IDs, filters, invalid JSON and empty patches
// Check defaults, duplicate numbers on create and edit, filtered totals and empty pages
// Include unallocated vehicles in the list
// Taking a vehicle out of service should give 409 while assigned and succeed after release
// Verify audit actor, action, target and rollback on audit failure

// TODO 3.5 Sanad
// Accept zero and both limits
// Reject missing, null, nonfinite or out of range coordinates
// Allow admins and current owners during dispatch
// Deny officers, other paramedics and previous owners
// Check both coordinates and timestamp change together only on success

// TODO 3.6 Sanad
// Test each reason separately including busy by vehicle and by profile
// Old locations and ended assignments shouldn't block dispatch
// Compare all four reads with an empty fleet and one spanning multiple pages
// Check ByID sees uncommitted changes through the same tx
