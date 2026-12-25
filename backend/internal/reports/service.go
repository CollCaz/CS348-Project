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

// normalize trims the text fields and reports whether the input is valid.
func (in *SubmitInput) normalize() bool {
	in.ContactPhone = strings.TrimSpace(in.ContactPhone)
	in.Category = strings.TrimSpace(in.Category)
	in.Description = strings.TrimSpace(in.Description)
	return textBetween(in.ContactPhone, 3, 20) && phonePattern.MatchString(in.ContactPhone) &&
		strings.ContainsAny(in.ContactPhone, "0123456789") &&
		slices.Contains(categories, in.Category) &&
		textBetween(in.Description, 5, 2000) &&
		in.Location.normalize()
}

func (l *Location) normalize() bool {
	l.Source = strings.TrimSpace(l.Source)
	if l.Address != nil {
		address := strings.TrimSpace(*l.Address)
		l.Address = &address
		if address == "" {
			l.Address = nil
		}
	}
	return within(l.Latitude, 90) && within(l.Longitude, 180) &&
		(l.Source == "gps" || l.Source == "manual") &&
		(l.Accuracy == nil || (*l.Accuracy >= 0 && !math.IsInf(*l.Accuracy, 1))) &&
		(l.Address == nil || textBetween(*l.Address, 1, 300))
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
	if !in.normalize() {
		return Receipt{}, errInvalidInput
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

func review(ctx context.Context, db *sqlx.DB, officerID, id int64, in ReviewInput) (Summary, error) {
	if !slices.Contains(categories, in.Category) || !slices.Contains(priorities, in.Priority) {
		return Summary{}, errInvalidInput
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
	updated, err := saveReview(ctx, tx, officerID, id, in)
	if err != nil {
		return Summary{}, err
	}
	if err := AppendHistory(ctx, tx, id, updated.Status, &officerID); err != nil {
		return Summary{}, err
	}
	if err := audit.Append(ctx, tx, officerID, "report.review", "report", id); err != nil {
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
