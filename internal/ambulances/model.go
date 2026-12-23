package ambulances

// TODO 3.3 Sanad
// Ambulance returns id, unit_number, plate_number and operational_status
// Use int64 for IDs and snake_case for JSON
// Include responder_id and responder_name from the allocated profile and user
// Both are null when unallocated and responder_id is the profile ID
//
// CreateInput needs unit_number and plate_number with optional operational_status
// UpdateInput accepts any of the same fields and keeps omitted values
// Trim both numbers as strings and keep leading zeros
// Each needs 1 to 30 characters and must be unique
// Status can be operational or out_of_service and defaults to operational on create

// TODO 3.5 Sanad
// Include latitude and longitude as *float64 and location_updated_at as *time.Time
// All three start as null and the timestamp goes out as RFC3339 in UTC
// LocationInput takes only latitude and longitude
// Require both even when one is zero so check presence separately
// Both must be finite with latitude from -90 to 90 and longitude from -180 to 180

// TODO 3.6 Sanad
// Add available as a bool and reason as a nullable string
// Use the first reason from repository.go or null when available
// These are read only and should never be stored
