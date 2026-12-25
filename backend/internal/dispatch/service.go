package dispatch

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"github.com/CollCaz/CS348-Project/internal/ambulances"
	"github.com/CollCaz/CS348-Project/internal/audit"
	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/notifications"
	"github.com/CollCaz/CS348-Project/internal/reports"
	"github.com/CollCaz/CS348-Project/internal/routing"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

var (
	ErrConflict = errors.New("dispatch conflict")
	errInvalid  = errors.New("invalid dispatch input")
)

type routeProvider interface {
	durationProvider
	Route(context.Context, routing.Point, routing.Point) (routing.Route, error)
}

func rankReportCandidates(ctx context.Context, db *sqlx.DB, reportID int64, provider durationProvider) (ranking, error) {
	var report struct {
		Status    string  `db:"status"`
		HasActive bool    `db:"has_active"`
		Latitude  float64 `db:"latitude"`
		Longitude float64 `db:"longitude"`
	}
	err := db.GetContext(ctx, &report, `SELECT r.status, l.latitude, l.longitude,
		EXISTS (SELECT 1 FROM dispatch_assignments a WHERE a.report_id = r.id AND a.status = 'active') AS has_active
		FROM emergency_reports r JOIN report_locations l ON l.report_id = r.id WHERE r.id = $1`, reportID)
	if err != nil {
		return ranking{}, err
	}
	if report.Status != "reviewed" || report.HasActive {
		return ranking{}, ErrConflict
	}

	vehicles, err := ambulances.Eligible(ctx, db)
	if err != nil {
		return ranking{}, err
	}
	candidates := make([]candidate, 0, len(vehicles))
	for _, vehicle := range vehicles {
		if vehicle.ResponderID == nil || vehicle.ResponderName == nil || vehicle.Latitude == nil || vehicle.Longitude == nil {
			return ranking{}, errors.New("eligible ambulance is missing dispatch details")
		}
		candidates = append(candidates, candidate{
			ambulanceID: vehicle.ID, unitNumber: vehicle.UnitNumber,
			responderID: *vehicle.ResponderID, responderName: *vehicle.ResponderName,
			location: routing.Point{Latitude: *vehicle.Latitude, Longitude: *vehicle.Longitude},
		})
	}
	return rankCandidates(ctx, candidates, routing.Point{Latitude: report.Latitude, Longitude: report.Longitude}, provider)
}

func assign(ctx context.Context, db *sqlx.DB, actorID, reportID, ambulanceID int64) (Assignment, error) {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback()

	report, err := reports.LockReport(ctx, tx, reportID)
	if err != nil {
		return Assignment{}, err
	}
	if report.Status != "reviewed" || ambulanceID <= 0 {
		return Assignment{}, ErrConflict
	}

	var ambulance struct {
		OperationalStatus string          `db:"operational_status"`
		Latitude          sql.NullFloat64 `db:"latitude"`
		Longitude         sql.NullFloat64 `db:"longitude"`
		LocationUpdatedAt sql.NullTime    `db:"location_updated_at"`
	}
	if err := tx.GetContext(ctx, &ambulance, `SELECT operational_status, latitude, longitude, location_updated_at
		FROM ambulances WHERE id = $1 FOR UPDATE`, ambulanceID); err != nil {
		return Assignment{}, err
	}
	var responder struct {
		ID         int64  `db:"id"`
		UserID     int64  `db:"user_id"`
		DutyStatus string `db:"duty_status"`
	}
	if err := tx.GetContext(ctx, &responder, `SELECT id, user_id, duty_status FROM responder_profiles
		WHERE ambulance_id = $1 FOR UPDATE`, ambulanceID); errors.Is(err, sql.ErrNoRows) {
		return Assignment{}, ErrConflict
	} else if err != nil {
		return Assignment{}, err
	}
	var user struct {
		Role     string `db:"role"`
		IsActive bool   `db:"is_active"`
	}
	if err := tx.GetContext(ctx, &user, `SELECT role, is_active FROM users WHERE id = $1 FOR UPDATE`, responder.UserID); err != nil {
		return Assignment{}, err
	}
	if ambulance.OperationalStatus != "operational" || user.Role != "paramedic" || !user.IsActive ||
		responder.DutyStatus != "on_duty" || !ambulance.Latitude.Valid || !ambulance.Longitude.Valid ||
		!ambulance.LocationUpdatedAt.Valid || !finite(ambulance.Latitude.Float64) || !finite(ambulance.Longitude.Float64) ||
		ambulance.Latitude.Float64 < -90 || ambulance.Latitude.Float64 > 90 ||
		ambulance.Longitude.Float64 < -180 || ambulance.Longitude.Float64 > 180 {
		return Assignment{}, ErrConflict
	}
	var active bool
	if err := tx.GetContext(ctx, &active, `SELECT EXISTS (
		SELECT 1 FROM dispatch_assignments WHERE status = 'active' AND (ambulance_id = $1 OR responder_id = $2))`, ambulanceID, responder.ID); err != nil {
		return Assignment{}, err
	}
	if active {
		return Assignment{}, ErrConflict
	}

	var assignmentID int64
	err = tx.GetContext(ctx, &assignmentID, `INSERT INTO dispatch_assignments
		(report_id, ambulance_id, responder_id, assigned_by, status)
		VALUES ($1, $2, $3, $4, 'active') RETURNING id`, reportID, ambulanceID, responder.ID, actorID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Assignment{}, ErrConflict
	}
	if err != nil {
		return Assignment{}, err
	}
	if _, err := reports.SetStatus(ctx, tx, reportID, "assigned", actorID); err != nil {
		return Assignment{}, err
	}
	if err := audit.Append(ctx, tx, actorID, "assignment.create", "assignment", assignmentID); err != nil {
		return Assignment{}, err
	}
	if err := notifications.NotifyAssigned(ctx, tx, assignmentID); err != nil {
		return Assignment{}, err
	}
	created, err := assignmentByID(ctx, tx, assignmentID)
	if err != nil {
		return Assignment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Assignment{}, err
	}
	return created, nil
}

func cancelAssignment(ctx context.Context, db *sqlx.DB, actorID, assignmentID int64) (Assignment, error) {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback()

	var reportID int64
	if err := tx.GetContext(ctx, &reportID, "SELECT report_id FROM dispatch_assignments WHERE id = $1", assignmentID); err != nil {
		return Assignment{}, err
	}
	report, err := reports.LockReport(ctx, tx, reportID)
	if err != nil {
		return Assignment{}, err
	}
	if report.Status != "assigned" && report.Status != "en_route" {
		return Assignment{}, ErrConflict
	}
	var activeID int64
	if err := tx.GetContext(ctx, &activeID, `SELECT id FROM dispatch_assignments
		WHERE id = $1 AND report_id = $2 AND status = 'active' FOR UPDATE`, assignmentID, reportID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Assignment{}, ErrConflict
		}
		return Assignment{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE dispatch_assignments SET status = 'cancelled', ended_at = statement_timestamp()
		WHERE id = $1`, assignmentID); err != nil {
		return Assignment{}, err
	}
	if _, err := reports.SetStatus(ctx, tx, reportID, "reviewed", actorID); err != nil {
		return Assignment{}, err
	}
	if err := notifications.NotifyCancelled(ctx, tx, assignmentID); err != nil {
		return Assignment{}, err
	}
	if err := audit.Append(ctx, tx, actorID, "assignment.cancel", "assignment", assignmentID); err != nil {
		return Assignment{}, err
	}
	updated, err := assignmentByID(ctx, tx, assignmentID)
	if err != nil {
		return Assignment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Assignment{}, err
	}
	return updated, nil
}

func progress(ctx context.Context, db *sqlx.DB, actor auth.User, assignmentID int64, next string) (Assignment, error) {
	if next != "en_route" && next != "arrived" && next != "completed" {
		return Assignment{}, errInvalid
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback()

	var reportID int64
	if err := tx.GetContext(ctx, &reportID, "SELECT report_id FROM dispatch_assignments WHERE id = $1", assignmentID); err != nil {
		return Assignment{}, err
	}
	report, err := reports.LockReport(ctx, tx, reportID)
	if err != nil {
		return Assignment{}, err
	}
	var current struct {
		ResponderID int64  `db:"responder_id"`
		UserID      int64  `db:"user_id"`
		Status      string `db:"status"`
	}
	if err := tx.GetContext(ctx, &current, `SELECT a.responder_id, p.user_id, a.status
		FROM dispatch_assignments a JOIN responder_profiles p ON p.id = a.responder_id
		WHERE a.id = $1 AND a.report_id = $2 FOR UPDATE OF a`, assignmentID, reportID); err != nil {
		return Assignment{}, err
	}
	if current.Status != "active" || actor.Role != "paramedic" || current.UserID != actor.ID {
		return Assignment{}, sql.ErrNoRows
	}
	expected := map[string]string{"assigned": "en_route", "en_route": "arrived", "arrived": "completed"}[report.Status]
	if expected == "" || next != expected {
		return Assignment{}, ErrConflict
	}
	if _, err := reports.SetStatus(ctx, tx, reportID, next, actor.ID); err != nil {
		return Assignment{}, err
	}
	if next == "completed" {
		if _, err := tx.ExecContext(ctx, `UPDATE dispatch_assignments SET status = 'completed', ended_at = statement_timestamp()
			WHERE id = $1 AND status = 'active'`, assignmentID); err != nil {
			return Assignment{}, err
		}
	}
	if err := audit.Append(ctx, tx, actor.ID, "assignment.progress", "assignment", assignmentID); err != nil {
		return Assignment{}, err
	}
	updated, err := assignmentByID(ctx, tx, assignmentID)
	if err != nil {
		return Assignment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Assignment{}, err
	}
	return updated, nil
}

func route(ctx context.Context, db *sqlx.DB, actor auth.User, id int64, provider routeProvider) (RouteResult, error) {
	_, points, err := assignmentForRoute(ctx, db, actor, id)
	if err != nil {
		return RouteResult{}, err
	}
	if !points.OriginLatitude.Valid || !points.OriginLongitude.Valid {
		return RouteResult{}, ErrConflict
	}
	origin := routing.Point{Latitude: points.OriginLatitude.Float64, Longitude: points.OriginLongitude.Float64}
	destination := routing.Point{Latitude: points.DestinationLatitude, Longitude: points.DestinationLongitude}
	result := RouteResult{Origin: origin, OriginUpdatedAt: points.OriginUpdatedAt.UTC(), Destination: destination, Reason: "route_unavailable"}
	if provider == nil {
		return result, nil
	}
	path, err := provider.Route(ctx, origin, destination)
	if err != nil {
		return result, nil
	}
	result.Available = true
	result.Geometry = &routeGeometry{Type: "LineString", Coordinates: path.Coordinates}
	result.DistanceMeters = path.DistanceMeters
	result.EstimatedDurationSeconds = path.DurationSeconds
	result.Reason = ""
	return result, nil
}

func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
