package users

// TODO 3.2 Sanad
// Start with table tests for the input rules in model.go
// Check email normalization, phone formats and password length including spaces
// Check that PATCH preserves omitted values and accepts false
// Reject empty patches, role changes, bad IDs and malformed or extra fields
//
// Use httptest for the handlers once my HTTP and auth helpers are ready
// Check admin access and 401 and 403 for each operation
// Check filtering, pagination, empty lists and that credentials never appear
//
// Keep unit tests independent of PostgreSQL
// Put database tests behind the integration build tag in users_integration_test.go
// Use my 1.7 helper for a fresh schema per test in ambulance_test
// Check duplicate normalized emails and that only paramedics get a profile
// Verify the default duty and allocation and rollback if profile creation fails
// Verify the stored hash accepts the new password and rejects the old one after reset
// Check reset and deactivation revoke only the target user's sessions
// Disabling an assigned paramedic should return 409 and leave sessions intact
// Check audit actor action and target and rollback if the audit write fails
// Try disabling the last admin and race two admin deactivations
// Coordinate the requests with channels and verify an active admin remains

// TODO 3.4 Sanad
// Test allocating, moving, omitting and clearing ambulance_id
// Check the profile lookup and staff list agree even without an ambulance
// Use different user and profile IDs so a mixup fails
// Reject allocation to nonparamedics and missing or already allocated vehicles
// Race two paramedics for one vehicle and expect one success and one 409
// Check both duty states and reject changing someone else's duty
// While assigned expect 409 on moving, unallocating or going off duty
// Check the same changes work after release and preserve assignment history
//
// Follow README.md for the Docker unit and integration commands
