package reports

// TODO 4.1 Amjad
// Start with the input and validation while I finish the shared helpers
// Keep your changes in this package and ask me if a contract is missing
// Use snake_case for JSON, int64 for IDs and time.Time in UTC for RFC3339 timestamps
//
// SubmitInput needs contact_phone, category, description and location
// Trim text and reject blank required fields
// Keep contact_phone as a string with 3 to 20 characters
// Require digits and allow a leading + and ordinary separators like spaces or dashes
// Description needs 5 to 2000 characters
// Accept traffic_accident, medical_emergency, injury or other for category
//
// Location needs latitude, longitude and source with optional accuracy and address
// Use *float64 for input coordinates so zero stays distinct from missing or null
// Require both coordinates and check they're finite
// Latitude goes from -90 to 90 and longitude from -180 to 180
// Source must be gps or manual
// Accuracy is in meters and must be finite and nonnegative if sent
// Keep missing accuracy distinct from zero and limit address to 300 characters
//
// Receipt returns only reference, status and created_at
// The reference is a UUID string generated on the server

// TODO 4.2 Amjad
// Tracking returns only reference, status, created_at and updated_at
// Use the report status even when an ambulance is assigned
// Keep both public responses separate from staff data

// TODO 4.3 Amjad
// Summary returns id, reference, category, status, priority, created_at and updated_at
// Detail adds contact_phone, description, reviewed_by, reviewed_at and location
// Include history entries with status, changed_by and created_at
// Allow null for the initial actor and for priority and review fields before assessment
//
// Include active_assignment or null when there's no active assignment
// Use Assignment with id, report_id, ambulance_id, responder_id, assigned_by, status,
// assigned_at, ended_at, report_status, unit_number and responder_name
// Keep ended_at nullable and keep assignment status separate from report_status
//
// Use Filters for optional status, category and priority
// Report statuses are pending, reviewed, assigned, en_route, arrived, completed and cancelled

// TODO 4.4 Amjad
// ReviewInput requires category and priority
// Use the same categories as submission and accept low, medium, high or critical for priority

// TODO 4.5 Amjad
// Cancellation only needs the path ID and returns the updated Summary
