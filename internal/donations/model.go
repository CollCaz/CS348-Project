package donations

// TODO 6.1 Sanad
// Start with the response and list query while I finish the shared helpers
// Keep your changes in this package and ask me if a contract is missing
//
// Use Donation for both lists and the create and update responses
// Return id, blood_group, hospital, contact_phone, description, status and created_at
// Use int64 for the ID and time.Time for created_at in UTC
// Use snake_case for JSON and RFC3339 for the timestamp
// Keep created_by in the database

// TODO 6.2 Sanad
// CreateInput needs blood_group, hospital, contact_phone and description
// Trim the text and reject blank fields
// Accept only A+, A-, B+, B-, AB+, AB-, O+ and O-
// Hospital needs 1 to 150 characters and description needs 5 to 2000
// Keep contact_phone as a string with 3 to 20 characters
// Require digits and allow a leading + and ordinary separators like spaces or dashes

// TODO 6.3 Sanad
// UpdateInput accepts any of the same fields plus status
// Only allow open or closed for status
// Keep omitted fields unchanged and reject nulls and empty patches
