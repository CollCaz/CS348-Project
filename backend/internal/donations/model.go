package donations

import (
	"encoding/json"
	"errors"
	"time"
)

type Donation struct {
	ID           int64     `json:"id"`
	BloodGroup   string    `db:"blood_group" json:"blood_group"`
	Hospital     string    `json:"hospital"`
	ContactPhone string    `db:"contact_phone" json:"contact_phone"`
	Description  string    `json:"description"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type CreateInput struct {
	BloodGroup   string `json:"blood_group"`
	Hospital     string `json:"hospital"`
	ContactPhone string `json:"contact_phone"`
	Description  string `json:"description"`
}

type UpdateInput struct {
	BloodGroup   optionalText `json:"blood_group"`
	Hospital     optionalText `json:"hospital"`
	ContactPhone optionalText `json:"contact_phone"`
	Description  optionalText `json:"description"`
	Status       optionalText `json:"status"`
}

// optionalText stays unset when the field is omitted and rejects null.
type optionalText struct {
	Set   bool
	Value string
}

func (o *optionalText) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return errors.New("null is not allowed")
	}
	o.Set = true
	return json.Unmarshal(data, &o.Value)
}

// pointer returns nil for omitted fields so SQL keeps the stored value.
func (o optionalText) pointer() *string {
	if !o.Set {
		return nil
	}
	return &o.Value
}
