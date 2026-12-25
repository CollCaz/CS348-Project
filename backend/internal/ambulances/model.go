package ambulances

import "time"

type Ambulance struct {
	ID                int64      `db:"id" json:"id"`
	UnitNumber        string     `db:"unit_number" json:"unit_number"`
	PlateNumber       string     `db:"plate_number" json:"plate_number"`
	OperationalStatus string     `db:"operational_status" json:"operational_status"`
	Latitude          *float64   `db:"latitude" json:"latitude"`
	Longitude         *float64   `db:"longitude" json:"longitude"`
	LocationUpdatedAt *time.Time `db:"location_updated_at" json:"location_updated_at"`
	ResponderID       *int64     `db:"responder_id" json:"responder_id"`
	ResponderName     *string    `db:"responder_name" json:"responder_name"`
	Available         bool       `db:"available" json:"available"`
	Reason            *string    `db:"reason" json:"reason"`
}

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
