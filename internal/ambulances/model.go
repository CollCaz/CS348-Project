package ambulances

// TODO 3.3 Sanad
// Ambulance returns id, unit_number, plate_number and operational_status
// Use int64 IDs and snake_case JSON
// Use the profile ID for responder_id and the user's name for responder_name
// Both are null when unallocated
//
// CreateInput requires both numbers with optional operational_status
// Keep leading zeros and require 1 to 30 characters after trimming
// Each number must be unique
// Status is operational by default or out_of_service
// UpdateInput accepts any of these fields and keeps omitted values

// TODO 3.5 Sanad
// LocationInput requires finite latitude and longitude including zero
// Latitude ranges from -90 to 90 and longitude from -180 to 180
// Ambulance uses *float64 for both and *time.Time for location_updated_at
// All three start null and timestamps use RFC3339 UTC

// TODO 3.6 Sanad
// Derive available as a bool and reason as a nullable string
