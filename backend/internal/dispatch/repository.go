package dispatch

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/jmoiron/sqlx"
)

const assignmentSelect = `SELECT a.id, a.report_id, a.ambulance_id, a.responder_id, a.assigned_by,
	a.status, a.assigned_at, a.ended_at, r.status AS report_status,
	m.unit_number, u.name AS responder_name
	FROM dispatch_assignments a
	JOIN emergency_reports r ON r.id = a.report_id
	JOIN ambulances m ON m.id = a.ambulance_id
	JOIN responder_profiles p ON p.id = a.responder_id
	JOIN users u ON u.id = p.user_id`

func assignmentByID(ctx context.Context, q sqlx.ExtContext, id int64) (Assignment, error) {
	var a Assignment
	err := sqlx.GetContext(ctx, q, &a, assignmentSelect+" WHERE a.id = $1", id)
	if err == nil {
		a.AssignedAt = a.AssignedAt.UTC()
		if a.EndedAt != nil {
			*a.EndedAt = a.EndedAt.UTC()
		}
	}
	return a, err
}

func listAssignments(ctx context.Context, q sqlx.ExtContext, actor auth.User, f assignmentFilters, page, limit int) ([]Assignment, int, error) {
	ownerID := int64(0)
	if actor.Role == "paramedic" {
		ownerID = actor.ID
	}
	const from = ` FROM dispatch_assignments a
		JOIN responder_profiles p ON p.id = a.responder_id
		WHERE ($1::text = '' OR a.status = $1)
		  AND ($2::bigint = 0 OR p.user_id = $2)`
	var total int
	if err := sqlx.GetContext(ctx, q, &total, "SELECT count(*)"+from, f.Status, ownerID); err != nil {
		return nil, 0, err
	}
	items := []Assignment{}
	err := sqlx.SelectContext(ctx, q, &items, assignmentSelect+` WHERE ($1::text = '' OR a.status = $1)
		AND ($2::bigint = 0 OR p.user_id = $2)
		ORDER BY a.assigned_at DESC, a.id DESC LIMIT $3 OFFSET $4`, f.Status, ownerID, limit, (page-1)*limit)
	for i := range items {
		items[i].AssignedAt = items[i].AssignedAt.UTC()
		if items[i].EndedAt != nil {
			*items[i].EndedAt = items[i].EndedAt.UTC()
		}
	}
	return items, total, err
}

func assignmentForRoute(ctx context.Context, db *sqlx.DB, actor auth.User, id int64) (Assignment, routePoints, error) {
	var row struct {
		Assignment
		routePoints
	}
	err := db.GetContext(ctx, &row, `SELECT a.id, a.report_id, a.ambulance_id, a.responder_id, a.assigned_by,
		a.status, a.assigned_at, a.ended_at, r.status AS report_status, m.unit_number, u.name AS responder_name,
		m.latitude AS origin_latitude, m.longitude AS origin_longitude, m.location_updated_at AS origin_updated_at,
		l.latitude AS destination_latitude, l.longitude AS destination_longitude
		FROM dispatch_assignments a
		JOIN emergency_reports r ON r.id = a.report_id
		JOIN ambulances m ON m.id = a.ambulance_id
		JOIN responder_profiles p ON p.id = a.responder_id
		JOIN users u ON u.id = p.user_id
		JOIN report_locations l ON l.report_id = r.id
		WHERE a.id = $1 AND a.status = 'active'
		AND ($2::text <> 'paramedic' OR p.user_id = $3)`, id, actor.Role, actor.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return Assignment{}, routePoints{}, sql.ErrNoRows
	}
	if err != nil {
		return Assignment{}, routePoints{}, err
	}
	row.Assignment.AssignedAt = row.Assignment.AssignedAt.UTC()
	return row.Assignment, row.routePoints, nil
}

type routePoints struct {
	OriginLatitude       sql.NullFloat64 `db:"origin_latitude"`
	OriginLongitude      sql.NullFloat64 `db:"origin_longitude"`
	OriginUpdatedAt      time.Time       `db:"origin_updated_at"`
	DestinationLatitude  float64         `db:"destination_latitude"`
	DestinationLongitude float64         `db:"destination_longitude"`
}
