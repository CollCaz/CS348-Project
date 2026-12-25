package users

import (
	"bytes"
	"encoding/json"
	"errors"
)

type User struct {
	ID        int64      `db:"id" json:"id"`
	Name      string     `db:"name" json:"name"`
	Email     string     `db:"email" json:"email"`
	Phone     string     `db:"phone" json:"phone"`
	Role      string     `db:"role" json:"role"`
	IsActive  bool       `db:"is_active" json:"is_active"`
	Responder *Responder `db:"-" json:"responder,omitempty"`
}

type Responder struct {
	ID         int64      `json:"id"`
	DutyStatus string     `json:"duty_status"`
	Ambulance  *Ambulance `json:"ambulance"`
}

type Ambulance struct {
	ID         int64  `json:"id"`
	UnitNumber string `json:"unit_number"`
}

type CreateInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type UpdateInput struct {
	Name     *string `json:"name,omitempty"`
	Email    *string `json:"email,omitempty"`
	Phone    *string `json:"phone,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
}

// UnmarshalJSON rejects null patch fields while preserving omitted fields.
func (in *UpdateInput) UnmarshalJSON(data []byte) error {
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
	type plain UpdateInput
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*plain)(in))
}

type ResetPasswordInput struct {
	NewPassword string `json:"new_password"`
}

// TODO 3.4 Sanad
// Only paramedics get responder in User
// Responder has profile id, duty_status and ambulance
// Ambulance is id and unit_number or null
// I'll reuse Responder for GET /api/auth/me
// For paramedics UpdateInput also accepts ambulance_id
// Omit to keep, send null to clear or a positive ID to allocate
// DutyInput takes duty_status only, either on_duty or off_duty
