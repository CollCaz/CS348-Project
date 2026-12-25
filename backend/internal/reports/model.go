package reports

import "time"

type SubmitInput struct {
	ContactPhone string   `json:"contact_phone"`
	Category     string   `json:"category"`
	Description  string   `json:"description"`
	Location     Location `json:"location"`
}

// Location uses pointers to tell zero coordinates apart from missing ones.
type Location struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Source    string   `json:"source"`
	Accuracy  *float64 `json:"accuracy"`
	Address   *string  `json:"address"`
}

type Receipt struct {
	Reference string    `json:"reference"`
	Status    string    `json:"status"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Tracking struct {
	Reference string    `json:"reference"`
	Status    string    `json:"status"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// Filters leaves omitted values empty.
type Filters struct {
	Status   string
	Category string
	Priority string
}

type Summary struct {
	ID        int64     `json:"id"`
	Reference string    `json:"reference"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	Priority  *string   `json:"priority"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type Detail struct {
	Summary
	ContactPhone     string         `db:"contact_phone" json:"contact_phone"`
	Description      string         `json:"description"`
	Location         Location       `json:"location"`
	ReviewedBy       *int64         `db:"reviewed_by" json:"reviewed_by"`
	ReviewedAt       *time.Time     `db:"reviewed_at" json:"reviewed_at"`
	History          []HistoryEntry `json:"history"`
	ActiveAssignment *Assignment    `json:"active_assignment"`
}

type HistoryEntry struct {
	Status    string    `json:"status"`
	ChangedBy *int64    `db:"changed_by" json:"changed_by"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Assignment struct {
	ID            int64      `json:"id"`
	ReportID      int64      `db:"report_id" json:"report_id"`
	AmbulanceID   int64      `db:"ambulance_id" json:"ambulance_id"`
	ResponderID   int64      `db:"responder_id" json:"responder_id"`
	AssignedBy    int64      `db:"assigned_by" json:"assigned_by"`
	Status        string     `json:"status"`
	AssignedAt    time.Time  `db:"assigned_at" json:"assigned_at"`
	EndedAt       *time.Time `db:"ended_at" json:"ended_at"`
	ReportStatus  string     `db:"report_status" json:"report_status"`
	UnitNumber    string     `db:"unit_number" json:"unit_number"`
	ResponderName string     `db:"responder_name" json:"responder_name"`
}

type ReviewInput struct {
	Category string `json:"category"`
	Priority string `json:"priority"`
}

// UpdateInput keeps the stored value of omitted fields. A location is replaced as a whole.
type UpdateInput struct {
	ContactPhone *string   `json:"contact_phone"`
	Category     *string   `json:"category"`
	Description  *string   `json:"description"`
	Priority     *string   `json:"priority"`
	Location     *Location `json:"location"`
}

func (s *Summary) toUTC() {
	s.CreatedAt, s.UpdatedAt = s.CreatedAt.UTC(), s.UpdatedAt.UTC()
}
