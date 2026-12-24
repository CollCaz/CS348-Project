package users

// TODO 3.2 Sanad
// User returns id, name, email, phone, role and is_active
// Use int64 IDs and snake_case JSON
// Never return or log passwords or hashes
//
// CreateInput requires name, email, phone, password and role
// Roles are admin, officer and paramedic
// UpdateInput accepts name, email, phone and is_active including false
// ResetPasswordInput only accepts new_password
//
// Trim text except passwords and lowercase email before validation
// Require a valid email, name of 2 to 100 characters and password of 8 to 128
// Phone needs 3 to 20 characters with digits
// Allow a leading + and spaces, dashes or parentheses

// TODO 3.4 Sanad
// Only paramedics get responder in User
// Responder has the profile id, duty_status and ambulance
// Return ambulance as id and unit_number or null
// I'll reuse Responder for GET /api/auth/me
//
// For paramedics UpdateInput also accepts ambulance_id
// Omit to keep, send null to clear or a positive ID to allocate
// DutyInput takes duty_status only, either on_duty or off_duty
