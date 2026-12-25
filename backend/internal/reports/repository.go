package reports

import (
	"context"
	"database/sql"
	"errors"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/jmoiron/sqlx"
)

const summaryColumns = "id, reference, category, status, priority, created_at, updated_at"

func insertReport(ctx context.Context, tx *sqlx.Tx, reference string, in SubmitInput) (int64, Receipt, error) {
	var row struct {
		ID int64
		Receipt
	}
	err := tx.GetContext(ctx, &row, `INSERT INTO emergency_reports (reference, contact_phone, category, description, status)
		VALUES ($1, $2, $3, $4, 'pending')
		RETURNING id, reference, status, created_at`, reference, in.ContactPhone, in.Category, in.Description)
	if err != nil {
		return 0, Receipt{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO report_locations (report_id, latitude, longitude, source, accuracy, address)
		VALUES ($1, $2, $3, $4, $5, $6)`, row.ID, in.Location.Latitude, in.Location.Longitude,
		in.Location.Source, in.Location.Accuracy, in.Location.Address)
	if err != nil {
		return 0, Receipt{}, err
	}
	row.CreatedAt = row.CreatedAt.UTC()
	return row.ID, row.Receipt, nil
}

// AppendHistory takes a nil changedBy for anonymous submissions.
// now() is when the transaction began, so statement_timestamp() keeps entries
// in order when transactions wait for the same report lock.
func AppendHistory(ctx context.Context, tx *sqlx.Tx, reportID int64, status string, changedBy *int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO status_history (report_id, status, changed_by, created_at)
		VALUES ($1, $2, $3, statement_timestamp())`, reportID, status, changedBy)
	return err
}

func track(ctx context.Context, q sqlx.ExtContext, reference string) (Tracking, error) {
	var t Tracking
	err := sqlx.GetContext(ctx, q, &t, `SELECT reference, status, created_at, updated_at
		FROM emergency_reports WHERE reference = $1`, reference)
	t.CreatedAt, t.UpdatedAt = t.CreatedAt.UTC(), t.UpdatedAt.UTC()
	return t, err
}

func listReports(ctx context.Context, q sqlx.ExtContext, filters Filters, page, limit int) ([]Summary, int, error) {
	const from = ` FROM emergency_reports
		WHERE ($1::text = '' OR status = $1)
		  AND ($2::text = '' OR category = $2)
		  AND ($3::text = '' OR priority = $3)`
	args := []any{filters.Status, filters.Category, filters.Priority}
	var total int
	if err := sqlx.GetContext(ctx, q, &total, "SELECT count(*)"+from, args...); err != nil {
		return nil, 0, err
	}

	order := "created_at DESC, id DESC"
	switch filters.Status {
	case "pending":
		order = "created_at, id"
	case "reviewed":
		order = `CASE priority WHEN 'critical' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END,
			created_at, id`
	}
	items := []Summary{}
	err := sqlx.SelectContext(ctx, q, &items, "SELECT "+summaryColumns+from+
		" ORDER BY "+order+" LIMIT $4 OFFSET $5", append(args, limit, (page-1)*limit)...)
	for i := range items {
		items[i].toUTC()
	}
	return items, total, err
}

// reportDetail returns sql.ErrNoRows when a paramedic has no active assignment to the report.
func reportDetail(ctx context.Context, q sqlx.ExtContext, id int64, actor auth.User) (Detail, error) {
	var d Detail
	err := sqlx.GetContext(ctx, q, &d, `SELECT r.id, r.reference, r.category, r.status, r.priority, r.created_at,
			r.updated_at, r.contact_phone, r.description, r.reviewed_by, r.reviewed_at,
			l.latitude AS "location.latitude", l.longitude AS "location.longitude", l.source AS "location.source",
			l.accuracy AS "location.accuracy", l.address AS "location.address"
		FROM emergency_reports r JOIN report_locations l ON l.report_id = r.id
		WHERE r.id = $1 AND ($2::text IN ('admin', 'officer') OR ($2 = 'paramedic' AND EXISTS (
			SELECT 1 FROM dispatch_assignments a JOIN responder_profiles p ON p.id = a.responder_id
			WHERE a.report_id = r.id AND a.status = 'active' AND p.user_id = $3)))`, id, actor.Role, actor.ID)
	if err != nil {
		return Detail{}, err
	}
	d.toUTC()
	if d.ReviewedAt != nil {
		*d.ReviewedAt = d.ReviewedAt.UTC()
	}

	d.History = []HistoryEntry{}
	err = sqlx.SelectContext(ctx, q, &d.History, `SELECT status, changed_by, created_at FROM status_history
		WHERE report_id = $1 ORDER BY created_at, id`, id)
	if err != nil {
		return Detail{}, err
	}
	for i := range d.History {
		d.History[i].CreatedAt = d.History[i].CreatedAt.UTC()
	}

	var a Assignment
	err = sqlx.GetContext(ctx, q, &a, `SELECT a.id, a.report_id, a.ambulance_id, a.responder_id, a.assigned_by, a.status,
			a.assigned_at, a.ended_at, r.status AS report_status, m.unit_number, u.name AS responder_name
		FROM dispatch_assignments a
		JOIN emergency_reports r ON r.id = a.report_id
		JOIN ambulances m ON m.id = a.ambulance_id
		JOIN responder_profiles p ON p.id = a.responder_id
		JOIN users u ON u.id = p.user_id
		WHERE a.report_id = $1 AND a.status = 'active'`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return d, nil
	}
	if err != nil {
		return Detail{}, err
	}
	a.AssignedAt = a.AssignedAt.UTC()
	d.ActiveAssignment = &a
	return d, nil
}

// LockReport holds the row until the caller's transaction ends.
func LockReport(ctx context.Context, tx *sqlx.Tx, id int64) (Summary, error) {
	var s Summary
	err := tx.GetContext(ctx, &s, "SELECT "+summaryColumns+" FROM emergency_reports WHERE id = $1 FOR UPDATE", id)
	s.toUTC()
	return s, err
}

func saveReview(ctx context.Context, tx *sqlx.Tx, reviewerID, id int64, in ReviewInput) (Summary, error) {
	var s Summary
	err := tx.GetContext(ctx, &s, `UPDATE emergency_reports
		SET status = 'reviewed', category = $2, priority = $3, reviewed_by = $4,
			reviewed_at = statement_timestamp(), updated_at = statement_timestamp()
		WHERE id = $1 RETURNING `+summaryColumns, id, in.Category, in.Priority, reviewerID)
	s.toUTC()
	return s, err
}

func saveUpdate(ctx context.Context, tx *sqlx.Tx, id int64, in UpdateInput) (Summary, error) {
	if l := in.Location; l != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE report_locations
			SET latitude = $2, longitude = $3, source = $4, accuracy = $5, address = $6
			WHERE report_id = $1`, id, l.Latitude, l.Longitude, l.Source, l.Accuracy, l.Address); err != nil {
			return Summary{}, err
		}
	}
	var s Summary
	err := tx.GetContext(ctx, &s, `UPDATE emergency_reports
		SET contact_phone = COALESCE($2, contact_phone), category = COALESCE($3, category),
			description = COALESCE($4, description), priority = COALESCE($5, priority),
			updated_at = statement_timestamp()
		WHERE id = $1 RETURNING `+summaryColumns, id, in.ContactPhone, in.Category, in.Description, in.Priority)
	s.toUTC()
	return s, err
}

// SetStatus records the change in history. The caller locks the report and validates the transition.
func SetStatus(ctx context.Context, tx *sqlx.Tx, id int64, status string, actorID int64) (Summary, error) {
	var s Summary
	err := tx.GetContext(ctx, &s, `UPDATE emergency_reports SET status = $2, updated_at = statement_timestamp()
		WHERE id = $1 RETURNING `+summaryColumns, id, status)
	if err != nil {
		return Summary{}, err
	}
	s.toUTC()
	return s, AppendHistory(ctx, tx, id, status, &actorID)
}
