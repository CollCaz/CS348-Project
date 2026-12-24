package dashboard

// TODO 8.1 Sanad
// Use the integration tag in dashboard_integration_test.go
// Use testutil.NewDB(t) and synthetic data for each database test
// Check empty and mixed data covering all seven statuses
// Add several history entries to one report and count only its current status

// TODO 8.2 Sanad
// Test an empty fleet and both operational statuses
// Check total equals operational plus out_of_service
// Compare available with the number of vehicles returned by ambulances.Eligible
// Cover busy vehicles and responders, off duty and inactive users
// Include unallocated vehicles and missing locations
// Check completed and cancelled assignments don't add to active_assignments or block availability

// TODO 8.3 Sanad
// Use httptest here for 401 without a session and 403 for officers and paramedics
// Check admins get 200 with both groups and all 12 integer counts including zeros
// Check the exact JSON keys and a generic 500 with no partial results on failure
