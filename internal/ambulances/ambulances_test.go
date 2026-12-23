package ambulances

// TODO 3.3 Sanad
// Start with table tests for the input rules in model.go
// Check that trimming keeps leading zeros
// Cover length limits, blank fields and both statuses
// Use httptest once my HTTP and auth helpers are ready
// Check 401 without a session and 403 for the wrong role
// Officers can list vehicles and only admins can create or edit them
// Reject bad IDs or filters, malformed JSON, unknown fields and empty patches
//
// Keep unit tests independent of PostgreSQL
// Put database tests behind the integration build tag in ambulances_integration_test.go
// Use my 1.7 helper for a fresh schema per test in ambulance_test
// Check defaults and duplicate unit and plate numbers on create and edit
// Check pagination, filtered totals, empty lists and vehicles with no paramedic
// Expect 409 when taking an assigned vehicle out of service and success after release
// Check audit actor action and target and rollback if the audit write fails

// TODO 3.5 Sanad
// Accept zero and both limits
// Reject missing, null, out of range and nonfinite coordinates
// Check admin access and the allocated paramedic's access even while assigned
// Reject officers and other paramedics including a previously allocated paramedic
// Check that both coordinates and the server timestamp change together
// A rejected update should leave the last location untouched

// TODO 3.6 Sanad
// Start with one eligible ambulance and change one condition at a time
// Check each reason in repository.go and test busy by vehicle and by profile separately
// Include an old valid location and completed and cancelled assignments
// Compare the list and ByID with Eligible and CountAvailable including an empty fleet
// Check Eligible includes vehicles beyond the first page
// Check ByID sees uncommitted changes when called with the same tx
//
// Follow README.md for the Docker unit and integration commands
