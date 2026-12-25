package ambulances

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"
)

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

type CreateInput struct {
	UnitNumber        string  `json:"unit_number"`
	PlateNumber       string  `json:"plate_number"`
	OperationalStatus *string `json:"operational_status,omitempty"`
}

type UpdateInput struct {
	UnitNumber        *string `json:"unit_number,omitempty"`
	PlateNumber       *string `json:"plate_number,omitempty"`
	OperationalStatus *string `json:"operational_status,omitempty"`
}

func (in *CreateInput) UnmarshalJSON(data []byte) error {
	type plain CreateInput
	return decodeObject(data, (*plain)(in))
}

func (in *UpdateInput) UnmarshalJSON(data []byte) error {
	type plain UpdateInput
	return decodeObject(data, (*plain)(in))
}

func decodeObject(data []byte, dst any) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields == nil {
		return errors.New("expected object")
	}
	for _, value := range fields {
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return errors.New("null is not allowed")
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

// TODO 3.5 Sanad
// LocationInput requires finite latitude and longitude including zero
// Latitude ranges from -90 to 90 and longitude from -180 to 180
// Ambulance uses *float64 for both and *time.Time for location_updated_at
// All three start null and timestamps use RFC3339 UTC
