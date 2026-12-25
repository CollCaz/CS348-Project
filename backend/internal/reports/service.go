package reports

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/CollCaz/CS348-Project/internal/audit"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/CollCaz/CS348-Project/internal/notifications"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

var (
	// ErrConflict means a duplicate reference or a blocked status transition.
	ErrConflict     = errors.New("report conflict")
	errInvalidInput = errors.New("invalid report input")
)

var (
	categories = []string{"traffic_accident", "medical_emergency", "injury", "other"}
	priorities = []string{"low", "medium", "high", "critical"}
	statuses   = []string{"pending", "reviewed", "assigned", "en_route", "arrived", "completed", "cancelled"}

	phonePattern     = regexp.MustCompile(`^\+?[0-9 ().-]+$`)
	referencePattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
)

// normalize trims the text fields and returns the invalid ones.
func (in *SubmitInput) normalize() httpx.FieldErrors {
	in.ContactPhone = strings.TrimSpace(in.ContactPhone)
	in.Category = strings.TrimSpace(in.Category)
	in.Description = strings.TrimSpace(in.Description)
	var fields httpx.FieldErrors
	fields.Check(validPhone(in.ContactPhone), "contact_phone", "Use 3 to 20 characters with digits and ordinary phone separators")
	fields.Check(slices.Contains(categories, in.Category), "category", "Choose a listed category")
	fields.Check(textBetween(in.Description, 5, 2000), "description", "Use 5 to 2000 characters")
	in.Location.normalize(&fields)
	return fields
}

// normalize trims the provided text fields and returns the invalid ones.
func (in *UpdateInput) normalize() httpx.FieldErrors {
	var fields httpx.FieldErrors
	if *in == (UpdateInput{}) {
		fields.Check(false, "body", "Provide at least one field")
		return fields
	}
	for _, field := range []*string{in.ContactPhone, in.Category, in.Description, in.Priority} {
		if field != nil {
			*field = strings.TrimSpace(*field)
		}
	}
	fields.Check(in.ContactPhone == nil || validPhone(*in.ContactPhone), "contact_phone", "Use 3 to 20 characters with digits and ordinary phone separators")
	fields.Check(in.Category == nil || slices.Contains(categories, *in.Category), "category", "Choose a listed category")
	fields.Check(in.Description == nil || textBetween(*in.Description, 5, 2000), "description", "Use 5 to 2000 characters")
	fields.Check(in.Priority == nil || slices.Contains(priorities, *in.Priority), "priority", "Choose a listed priority")
	if in.Location != nil {
		in.Location.normalize(&fields)
	}
	return fields
}

func validPhone(s string) bool {
	return textBetween(s, 3, 20) && phonePattern.MatchString(s) && strings.ContainsAny(s, "0123456789")
}

func (l *Location) normalize(fields *httpx.FieldErrors) {
	l.Source = strings.TrimSpace(l.Source)
	if l.Address != nil {
		address := strings.TrimSpace(*l.Address)
		l.Address = &address
		if address == "" {
			l.Address = nil
		}
	}
	fields.Check(within(l.Latitude, 90), "location.latitude", "Use a number from -90 to 90")
	fields.Check(within(l.Longitude, 180), "location.longitude", "Use a number from -180 to 180")
	fields.Check(l.Source == "gps" || l.Source == "manual", "location.source", "Use gps or manual")
	fields.Check(l.Accuracy == nil || (*l.Accuracy >= 0 && !math.IsInf(*l.Accuracy, 1)),
		"location.accuracy", "Use a nonnegative number")
	fields.Check(l.Address == nil || textBetween(*l.Address, 1, 300), "location.address", "Use at most 300 characters")
}

// textBetween counts characters like the schema and rejects NUL, which PostgreSQL cannot store.
func textBetween(s string, shortest, longest int) bool {
	n := utf8.RuneCountInString(s)
	return n >= shortest && n <= longest && !strings.ContainsRune(s, 0)
}

// within rejects missing and nonfinite values because comparisons with NaN are false.
func within(value *float64, limit float64) bool {
	return value != nil && *value >= -limit && *value <= limit
}

func (f Filters) valid() bool {
	return (f.Status == "" || slices.Contains(statuses, f.Status)) &&
		(f.Category == "" || slices.Contains(categories, f.Category)) &&
		(f.Priority == "" || slices.Contains(priorities, f.Priority))
}

func newReference() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80 // RFC 9562 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func submit(ctx context.Context, db *sqlx.DB, in SubmitInput) (Receipt, error) {
	if fields := in.normalize(); len(fields) > 0 {
		return Receipt{}, httpx.InvalidFields(errInvalidInput, fields)
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Receipt{}, err
	}
	defer tx.Rollback()

	id, receipt, err := insertReport(ctx, tx, newReference(), in)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "emergency_reports_reference_key" {
		return Receipt{}, ErrConflict
	}
	if err != nil {
		return Receipt{}, err
	}
	if err := AppendHistory(ctx, tx, id, receipt.Status, nil); err != nil {
		return Receipt{}, err
	}
	if err := notifications.NotifyNewReport(ctx, tx, id); err != nil {
		return Receipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return Receipt{}, err
	}
	return receipt, nil
}

func review(ctx context.Context, db *sqlx.DB, reviewerID, id int64, in ReviewInput) (Summary, error) {
	var fields httpx.FieldErrors
	fields.Check(slices.Contains(categories, in.Category), "category", "Choose a listed category")
	fields.Check(slices.Contains(priorities, in.Priority), "priority", "Choose a listed priority")
	if len(fields) > 0 {
		return Summary{}, httpx.InvalidFields(errInvalidInput, fields)
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Summary{}, err
	}
	defer tx.Rollback()

	current, err := LockReport(ctx, tx, id)
	if err != nil {
		return Summary{}, err
	}
	if current.Status != "pending" {
		return Summary{}, ErrConflict
	}
	updated, err := saveReview(ctx, tx, reviewerID, id, in)
	if err != nil {
		return Summary{}, err
	}
	if err := AppendHistory(ctx, tx, id, updated.Status, &reviewerID); err != nil {
		return Summary{}, err
	}
	if err := audit.Append(ctx, tx, reviewerID, "report.review", "report", id); err != nil {
		return Summary{}, err
	}
	if err := tx.Commit(); err != nil {
		return Summary{}, err
	}
	return updated, nil
}

// update corrects report details without changing the status or the recorded reviewer.
func update(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (Summary, error) {
	if fields := in.normalize(); len(fields) > 0 {
		return Summary{}, httpx.InvalidFields(errInvalidInput, fields)
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Summary{}, err
	}
	defer tx.Rollback()

	current, err := LockReport(ctx, tx, id)
	if err != nil {
		return Summary{}, err
	}
	if current.Status == "completed" || current.Status == "cancelled" {
		return Summary{}, ErrConflict
	}
	// Review sets the first priority.
	if current.Status == "pending" && in.Priority != nil {
		return Summary{}, ErrConflict
	}
	updated, err := saveUpdate(ctx, tx, id, in)
	if err != nil {
		return Summary{}, err
	}
	if err := audit.Append(ctx, tx, actorID, "report.update", "report", id); err != nil {
		return Summary{}, err
	}
	if err := tx.Commit(); err != nil {
		return Summary{}, err
	}
	return updated, nil
}

func cancel(ctx context.Context, db *sqlx.DB, actorID, id int64) (Summary, error) {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Summary{}, err
	}
	defer tx.Rollback()

	current, err := LockReport(ctx, tx, id)
	if err != nil {
		return Summary{}, err
	}
	if current.Status != "pending" && current.Status != "reviewed" && current.Status != "assigned" {
		return Summary{}, ErrConflict
	}
	if current.Status == "assigned" {
		var assignmentID int64
		if err := tx.GetContext(ctx, &assignmentID, `SELECT id FROM dispatch_assignments
			WHERE report_id = $1 AND status = 'active' FOR UPDATE`, id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return Summary{}, ErrConflict
			}
			return Summary{}, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE dispatch_assignments
			SET status = 'cancelled', ended_at = statement_timestamp() WHERE id = $1`, assignmentID); err != nil {
			return Summary{}, err
		}
		if err := notifications.NotifyCancelled(ctx, tx, assignmentID); err != nil {
			return Summary{}, err
		}
	}
	updated, err := SetStatus(ctx, tx, id, "cancelled", actorID)
	if err != nil {
		return Summary{}, err
	}
	if err := audit.Append(ctx, tx, actorID, "report.cancel", "report", id); err != nil {
		return Summary{}, err
	}
	if err := tx.Commit(); err != nil {
		return Summary{}, err
	}
	return updated, nil
}
