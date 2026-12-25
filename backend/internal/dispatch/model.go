package dispatch

import (
	"time"

	"github.com/CollCaz/CS348-Project/internal/routing"
)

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

type RouteResult struct {
	Available                bool           `json:"available"`
	Origin                   routing.Point  `json:"origin"`
	OriginUpdatedAt          time.Time      `json:"origin_updated_at"`
	Destination              routing.Point  `json:"destination"`
	Geometry                 *routeGeometry `json:"geometry"`
	DistanceMeters           *float64       `json:"distance_meters"`
	EstimatedDurationSeconds *float64       `json:"estimated_duration_seconds"`
	Reason                   string         `json:"reason,omitempty"`
}

type routeGeometry struct {
	Type        string       `json:"type"`
	Coordinates [][2]float64 `json:"coordinates"`
}

type assignInput struct {
	AmbulanceID int64 `json:"ambulance_id"`
}

type progressInput struct {
	Status string `json:"status"`
}

type assignmentFilters struct {
	Status string
}
