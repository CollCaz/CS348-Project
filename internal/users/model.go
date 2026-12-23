package users

// TODO 3.2 Sanad
// Start with the inputs and validation while I finish the shared helpers
// Keep your changes in users and ambulances and ask me if a contract is missing
//
// User returns id, name, email, phone, role and is_active
// Use int64 for IDs and snake_case for JSON
// Keep passwords and hashes out of responses and logs
//
// CreateInput needs name, email, phone, password and role
// The roles are admin, officer and paramedic
// UpdateInput accepts name, email, phone and is_active
// All four are optional and false must work for is_active
// ResetPasswordInput only takes new_password
//
// Trim ordinary text and lowercase the email before validating it
// Check for a valid email and a name between 2 and 100 characters
// Phone needs 3 to 20 characters with digits and an optional leading +
// Allow spaces, dashes and parentheses
// Passwords need 8 to 128 characters and should never be trimmed

// TODO 3.4 Sanad
// Add responder to User for paramedics only
// Responder returns the profile id, duty_status and ambulance
// Set ambulance to an object with id and unit_number or null if unallocated
// I'll use the same Responder for GET /api/auth/me
//
// Add ambulance_id to UpdateInput for paramedics only
// Omitted keeps the current allocation and null removes it
// A positive ID sets it so keep track of whether the field was sent
// DutyInput only takes duty_status which is on_duty or off_duty
