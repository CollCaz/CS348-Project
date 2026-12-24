package users

// TODO 3.2 Sanad
// Use httptest here and the integration tag in users_integration_test.go
// Use synthetic data and my 1.7 helper for one schema per test in ambulance_test
//
// Test email normalization, phone formats and password length including spaces
// PATCH must preserve omitted fields and accept false
// Reject bad IDs, empty patches, role changes and malformed or extra fields
// Check admin access, 401, 403, filters, empty pages and credential privacy
//
// Check duplicate normalized emails and that only paramedics get profiles
// Verify profile defaults and rollback on profile failure
// Verify only the new password works after reset
// Reset and deactivation revoke only the target's sessions
// A busy paramedic keeps their sessions on 409
// Check audit actor, action, target and rollback on audit failure
// Race two admin deactivations using channels and protect the last active admin

// TODO 3.4 Sanad
// Cover allocating, moving, omitting and clearing ambulance_id
// Compare list and profile results with distinct user and profile IDs
// Reject nonparamedics and missing or taken vehicles
// Race two allocations for one vehicle and expect one success and one 409
// Test both duty states and deny changes to someone else's duty
// Check busy restrictions before release and success afterward with history intact
