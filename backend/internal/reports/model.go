package reports

// TODO 4.1 Amjad
// Use snake_case JSON, int64 IDs and time.Time in RFC3339 UTC
// SubmitInput requires these fields after trimming
//   contact_phone  3 to 20 characters with digits, optional leading + and separators
//   category       traffic_accident, medical_emergency, injury or other
//   description    5 to 2000 characters
//   location       Location with latitude, longitude and source
//
// Require finite *float64 coordinates including zero
// Latitude ranges from -90 to 90 and longitude from -180 to 180
// Source must be gps or manual
// Optional accuracy in meters must be finite and nonnegative
// Keep zero distinct from missing
// Optional address allows up to 300 characters
//
// Receipt returns only reference, status and created_at

// TODO 4.2 Amjad
// Tracking returns only reference, status, created_at and updated_at
// Both public responses use the UUID string and report status

// TODO 4.3 Amjad
// Summary returns id, reference, category, status, priority, created_at and updated_at
// Detail adds contact_phone, description, location, reviewed_by and reviewed_at
// Keep priority and review fields null until assessment
// Include history with status, changed_by and created_at
// The initial changed_by is null
//
// Return active_assignment as null or Assignment with id, report_id, ambulance_id,
// responder_id, assigned_by, status, assigned_at, nullable ended_at, report_status,
// unit_number and responder_name
//
// Use Filters for optional status, category and priority
// Statuses are pending, reviewed, assigned, en_route, arrived, completed and cancelled

// TODO 4.4 Amjad
// ReviewInput requires a valid category and priority of low, medium, high or critical

// TODO 4.5 Amjad
// Cancellation takes only the path ID
