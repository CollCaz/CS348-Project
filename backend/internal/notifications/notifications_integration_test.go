//go:build integration

package notifications

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

// seed creates admin 1, officers 2 and 3, inactive officer 4 and paramedics 5 and 6.
// Paramedic 5 has profile 2 and paramedic 6 has profile 1. Reports are 1 and 2.
func seed(t *testing.T) *sqlx.DB {
	t.Helper()
	db := testutil.NewDB(t)
	for _, query := range []string{
		`INSERT INTO users (name, email, phone, password_hash, role, is_active) VALUES
			('Admin', 'admin@example.org', '100', 'unused', 'admin', true),
			('Officer A', 'a@example.org', '101', 'unused', 'officer', true),
			('Officer B', 'b@example.org', '102', 'unused', 'officer', true),
			('Officer C', 'c@example.org', '103', 'unused', 'officer', false),
			('Medic A', 'ma@example.org', '104', 'unused', 'paramedic', true),
			('Medic B', 'mb@example.org', '105', 'unused', 'paramedic', true)`,
		`INSERT INTO ambulances (unit_number, plate_number) VALUES ('U1', 'P1')`,
		`INSERT INTO responder_profiles (user_id, ambulance_id) VALUES (6, NULL), (5, 1)`,
		`INSERT INTO emergency_reports (reference, contact_phone, category, description) VALUES
			('00000000-0000-4000-8000-000000000001', '555', 'injury', 'Synthetic one'),
			('00000000-0000-4000-8000-000000000002', '555', 'injury', 'Synthetic two')`,
	} {
		_, err := db.ExecContext(t.Context(), query)
		require.NoError(t, err)
	}
	return db
}

type row struct {
	UserID    int64      `db:"user_id"`
	ReportID  *int64     `db:"report_id"`
	Message   string     `db:"message"`
	ReadAt    *time.Time `db:"read_at"`
	CreatedAt time.Time  `db:"created_at"`
}

func rows(t *testing.T, db *sqlx.DB) []row {
	t.Helper()
	var got []row
	require.NoError(t, db.SelectContext(t.Context(), &got,
		"SELECT user_id, report_id, message, read_at, created_at FROM notifications ORDER BY id"))
	return got
}

func inTx(t *testing.T, db *sqlx.DB, commit bool, notify func(*sqlx.Tx) error) error {
	t.Helper()
	tx, err := db.BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	if err := notify(tx); err != nil {
		return err
	}
	if commit {
		require.NoError(t, tx.Commit())
	}
	return nil
}

func TestNotifyNewReport(t *testing.T) {
	db := seed(t)
	notify := func(reportID int64) func(*sqlx.Tx) error {
		return func(tx *sqlx.Tx) error { return NotifyNewReport(t.Context(), tx, reportID) }
	}
	require.NoError(t, inTx(t, db, false, notify(2)))
	require.Empty(t, rows(t, db))

	require.NoError(t, inTx(t, db, true, notify(2)))
	got := rows(t, db)
	require.Len(t, got, 2)
	require.ElementsMatch(t, []int64{2, 3}, []int64{got[0].UserID, got[1].UserID})
	for _, n := range got {
		require.Equal(t, int64(2), *n.ReportID)
		require.Equal(t, "New report", n.Message)
		require.Nil(t, n.ReadAt)
		require.False(t, n.CreatedAt.IsZero())
	}
	require.Error(t, inTx(t, db, true, notify(99)))

	_, err := db.ExecContext(t.Context(), "UPDATE users SET is_active = false WHERE role = 'officer'")
	require.NoError(t, err)
	require.NoError(t, inTx(t, db, true, notify(1)))
	require.Len(t, rows(t, db), 2)
}

func TestNotifyParamedic(t *testing.T) {
	db := seed(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO dispatch_assignments
		(report_id, ambulance_id, responder_id, assigned_by, status) VALUES (2, 1, 2, 2, 'active')`)
	require.NoError(t, err)
	assigned := func(tx *sqlx.Tx) error { return NotifyAssigned(ctx, tx, 1) }
	require.NoError(t, inTx(t, db, false, assigned))
	require.Empty(t, rows(t, db))
	require.NoError(t, inTx(t, db, true, assigned))

	// The vehicle moves to the other paramedic after the assignment ends.
	_, err = db.ExecContext(ctx, "UPDATE dispatch_assignments SET status = 'cancelled', ended_at = now()")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE responder_profiles SET ambulance_id = NULL WHERE id = 2")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE responder_profiles SET ambulance_id = 1 WHERE id = 1")
	require.NoError(t, err)
	require.NoError(t, inTx(t, db, true, func(tx *sqlx.Tx) error { return NotifyCancelled(ctx, tx, 1) }))

	got := rows(t, db)
	require.Len(t, got, 2)
	for i, message := range []string{"New assignment", "Assignment cancelled"} {
		require.Equal(t, int64(5), got[i].UserID)
		require.Equal(t, int64(2), *got[i].ReportID)
		require.Equal(t, message, got[i].Message)
		require.Nil(t, got[i].ReadAt)
		require.False(t, got[i].CreatedAt.IsZero())
	}
}

func TestNotifyErrorsReachCaller(t *testing.T) {
	db := seed(t)
	for _, notify := range []func(context.Context, *sqlx.Tx, int64) error{NotifyAssigned, NotifyCancelled} {
		require.ErrorIs(t, inTx(t, db, true, func(tx *sqlx.Tx) error { return notify(t.Context(), tx, 99) }), sql.ErrNoRows)
	}
	_, err := db.ExecContext(t.Context(), "DROP TABLE notifications")
	require.NoError(t, err)
	require.Error(t, inTx(t, db, true, func(tx *sqlx.Tx) error { return NotifyNewReport(t.Context(), tx, 1) }))
}

func TestList(t *testing.T) {
	db := seed(t)
	h := Handler{DB: db}
	_, err := db.ExecContext(t.Context(), `INSERT INTO notifications (user_id, report_id, message, read_at, created_at) VALUES
		(2, 1, 'New report', NULL, '2026-10-01 14:00:00+02'),
		(2, NULL, 'New report', '2026-10-02 14:00:00+02', '2026-10-01 14:00:00+02'),
		(2, 2, 'New report', NULL, '2026-09-01 12:00:00+00'),
		(1, 1, 'New report', NULL, '2026-10-01 12:00:00+00'),
		(5, 2, 'New assignment', '2026-10-01 13:00:00+00', '2026-10-01 12:00:00+00')`)
	require.NoError(t, err)
	const (
		one   = `{"id":1,"report_id":1,"message":"New report","read_at":null,"created_at":"2026-10-01T12:00:00Z"}`
		two   = `{"id":2,"report_id":null,"message":"New report","read_at":"2026-10-02T12:00:00Z","created_at":"2026-10-01T12:00:00Z"}`
		three = `{"id":3,"report_id":2,"message":"New report","read_at":null,"created_at":"2026-09-01T12:00:00Z"}`
		four  = `{"id":4,"report_id":1,"message":"New report","read_at":null,"created_at":"2026-10-01T12:00:00Z"}`
		five  = `{"id":5,"report_id":2,"message":"New assignment","read_at":"2026-10-01T13:00:00Z","created_at":"2026-10-01T12:00:00Z"}`
	)
	officer := auth.User{ID: 2, Role: "officer"}
	for _, tc := range []struct {
		user        auth.User
		query, want string
	}{
		{officer, "", `{"items":[` + two + `,` + one + `,` + three + `],"page":1,"limit":20,"total":3}`},
		{officer, "?unread=true", `{"items":[` + one + `,` + three + `],"page":1,"limit":20,"total":2}`},
		{officer, "?unread=false", `{"items":[` + two + `],"page":1,"limit":20,"total":1}`},
		{officer, "?page=2&limit=1", `{"items":[` + one + `],"page":2,"limit":1,"total":3}`},
		{officer, "?unread=true&page=2&limit=1", `{"items":[` + three + `],"page":2,"limit":1,"total":2}`},
		{officer, "?page=9", `{"items":[],"page":9,"limit":20,"total":3}`},
		{auth.User{ID: 1, Role: "admin"}, "", `{"items":[` + four + `],"page":1,"limit":20,"total":1}`},
		{auth.User{ID: 5, Role: "paramedic"}, "", `{"items":[` + five + `],"page":1,"limit":20,"total":1}`},
		{auth.User{ID: 6, Role: "paramedic"}, "", `{"items":[],"page":1,"limit":20,"total":0}`},
	} {
		w := send(h, tc.user, "GET", "/api/notifications"+tc.query)
		require.Equal(t, http.StatusOK, w.Code, tc.query)
		require.JSONEq(t, tc.want, w.Body.String(), tc.query)
	}
}

func TestMarkRead(t *testing.T) {
	db := seed(t)
	h := Handler{DB: db}
	_, err := db.ExecContext(t.Context(), `INSERT INTO notifications (user_id, report_id, message) VALUES
		(2, 1, 'New report'), (2, 2, 'New report'), (3, 1, 'New report')`)
	require.NoError(t, err)
	officer := auth.User{ID: 2, Role: "officer"}

	for _, user := range []auth.User{{ID: 1, Role: "admin"}, {ID: 3, Role: "officer"}, {ID: 5, Role: "paramedic"}} {
		require.Equal(t, http.StatusNotFound, send(h, user, "PATCH", "/api/notifications/1/read").Code)
	}
	require.Equal(t, http.StatusNotFound, send(h, officer, "PATCH", "/api/notifications/99/read").Code)
	for _, n := range rows(t, db) {
		require.Nil(t, n.ReadAt)
	}

	first := send(h, officer, "PATCH", "/api/notifications/1/read")
	require.Equal(t, http.StatusOK, first.Code)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(first.Body.Bytes(), &fields))
	require.Len(t, fields, 5)
	require.Equal(t, float64(1), fields["id"])
	require.Equal(t, float64(1), fields["report_id"])
	require.Equal(t, "New report", fields["message"])
	require.Regexp(t, "Z$", fields["read_at"])
	require.Regexp(t, "Z$", fields["created_at"])

	again := send(h, officer, "PATCH", "/api/notifications/1/read")
	require.Equal(t, http.StatusOK, again.Code)
	require.JSONEq(t, first.Body.String(), again.Body.String())
	got := rows(t, db)
	require.NotNil(t, got[0].ReadAt)
	require.Nil(t, got[1].ReadAt)
	require.Nil(t, got[2].ReadAt)
}

func TestUnexpectedErrorsAreGeneric(t *testing.T) {
	db := seed(t)
	_, err := db.ExecContext(t.Context(), "DROP TABLE notifications")
	require.NoError(t, err)
	for method, path := range map[string]string{"GET": "/api/notifications", "PATCH": "/api/notifications/1/read"} {
		w := send(Handler{DB: db}, auth.User{ID: 2, Role: "officer"}, method, path)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		require.JSONEq(t, `{"error":{"code":"internal_error","message":"Internal server error"}}`, w.Body.String())
	}
}
