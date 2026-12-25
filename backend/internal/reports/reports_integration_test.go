//go:build integration

package reports

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

const internalError = `{"error":{"code":"internal_error","message":"Internal server error"}}`

var (
	admin    = auth.User{ID: 1, Role: "admin"}
	officer  = auth.User{ID: 2, Role: "officer"}
	officerB = auth.User{ID: 3, Role: "officer"}
	medic    = auth.User{ID: 4, Role: "paramedic"}
	medicB   = auth.User{ID: 5, Role: "paramedic"}
)

func exec(t *testing.T, db *sqlx.DB, query string, args ...any) {
	t.Helper()
	_, err := db.ExecContext(t.Context(), query, args...)
	require.NoError(t, err)
}

func count(t *testing.T, db *sqlx.DB, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, db.GetContext(t.Context(), &n, "SELECT count(*) FROM "+query, args...))
	return n
}

// newDB creates the five users above. Medic 4 has profile 2 and medic 5 has profile 1.
func newDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db := testutil.NewDB(t)
	exec(t, db, `INSERT INTO users (name, email, phone, password_hash, role) VALUES
		('Admin', 'admin@example.org', '100', 'unused', 'admin'),
		('Officer A', 'a@example.org', '101', 'unused', 'officer'),
		('Officer B', 'b@example.org', '102', 'unused', 'officer'),
		('Medic A', 'ma@example.org', '103', 'unused', 'paramedic'),
		('Medic B', 'mb@example.org', '104', 'unused', 'paramedic')`)
	exec(t, db, `INSERT INTO ambulances (unit_number, plate_number) VALUES ('U1', 'P1'), ('U2', 'P2')`)
	exec(t, db, `INSERT INTO responder_profiles (user_id, ambulance_id) VALUES (5, 2), (4, 1)`)
	return db
}

// addReport stores a report directly. An empty priority means it has no review.
func addReport(t *testing.T, db *sqlx.DB, status, category, priority, created string) int64 {
	t.Helper()
	var id int64
	require.NoError(t, db.GetContext(t.Context(), &id, `INSERT INTO emergency_reports
		(reference, contact_phone, category, description, status, priority, reviewed_by, reviewed_at, created_at, updated_at)
		VALUES (gen_random_uuid(), '555-0100', $1, 'Synthetic report', $2, NULLIF($3, ''),
			CASE WHEN $3 <> '' THEN 2 END, CASE WHEN $3 <> '' THEN $4::timestamptz END, $4, $4)
		RETURNING id`, category, status, priority, created))
	exec(t, db, `INSERT INTO report_locations (report_id, latitude, longitude, source) VALUES ($1, 0, 10.5, 'manual')`, id)
	return id
}

const day = "2026-10-01 14:00:00+02"

func decode[T any](t *testing.T, body string) T {
	t.Helper()
	var value T
	require.NoError(t, json.Unmarshal([]byte(body), &value))
	return value
}

func keys(t *testing.T, body string) []string {
	t.Helper()
	var got []string
	for key := range decode[map[string]any](t, body) {
		got = append(got, key)
	}
	return got
}

func TestSubmitStoresReport(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	body := `{"contact_phone":" +1 555-0100 ","category":" injury ","description":"  Synthetic injury  ",
		"location":{"latitude":0,"longitude":-180,"source":"gps","accuracy":0,"address":"  Demo street  "}}`
	w := send(h, auth.User{}, "POST", "/api/reports", body)
	require.Equal(t, http.StatusCreated, w.Code)
	require.ElementsMatch(t, []string{"reference", "status", "created_at"}, keys(t, w.Body.String()))
	first := decode[Receipt](t, w.Body.String())
	require.Regexp(t, `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, first.Reference)
	require.Equal(t, "pending", first.Status)
	require.Equal(t, time.UTC, first.CreatedAt.Location())

	require.Equal(t, 1, count(t, db, `emergency_reports WHERE id = 1 AND reference = $1 AND contact_phone = '+1 555-0100'
		AND category = 'injury' AND description = 'Synthetic injury' AND status = 'pending'
		AND num_nonnulls(priority, reviewed_by, reviewed_at) = 0`, first.Reference))
	require.Equal(t, 1, count(t, db, `report_locations WHERE report_id = 1 AND latitude = 0 AND longitude = -180
		AND source = 'gps' AND accuracy = 0 AND address = 'Demo street'`))
	require.Equal(t, 1, count(t, db, "status_history"))
	require.Equal(t, 1, count(t, db, "status_history WHERE report_id = 1 AND status = 'pending' AND changed_by IS NULL"))
	require.Zero(t, count(t, db, "audit_logs"))
	require.Equal(t, 2, count(t, db, "notifications WHERE report_id = 1 AND message = 'New report' AND read_at IS NULL"))

	w = send(h, auth.User{}, "POST", "/api/reports", validReport)
	require.Equal(t, http.StatusCreated, w.Code)
	require.NotEqual(t, first.Reference, decode[Receipt](t, w.Body.String()).Reference)
	require.Equal(t, 1, count(t, db, "report_locations WHERE report_id = 2 AND accuracy IS NULL AND address IS NULL"))
}

func TestSubmitRollsBackWhenNotificationFails(t *testing.T) {
	db := newDB(t)
	exec(t, db, "ALTER TABLE notifications ADD CONSTRAINT forced_failure CHECK (false)")
	w := send(Handler{DB: db}, auth.User{}, "POST", "/api/reports", validReport)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, 0, count(t, db, "emergency_reports"))
	require.Equal(t, 0, count(t, db, "report_locations"))
	require.Equal(t, 0, count(t, db, "status_history"))
	require.Equal(t, 0, count(t, db, "notifications"))
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestSubmitDuplicateReference(t *testing.T) {
	db := newDB(t)
	// Fix the random source so both reports get the same reference.
	original := rand.Reader
	rand.Reader = zeroReader{}
	t.Cleanup(func() { rand.Reader = original })

	require.Equal(t, http.StatusCreated, send(Handler{DB: db}, auth.User{}, "POST", "/api/reports", validReport).Code)
	w := send(Handler{DB: db}, auth.User{}, "POST", "/api/reports", validReport)
	require.Equal(t, http.StatusConflict, w.Code)
	require.NotContains(t, w.Body.String(), "00000000")
	for _, table := range []string{"emergency_reports", "report_locations", "status_history"} {
		require.Equal(t, 1, count(t, db, table))
	}
}

func TestReferenceIsRequiredInPostgres(t *testing.T) {
	db := newDB(t)
	_, err := db.ExecContext(t.Context(), `INSERT INTO emergency_reports (contact_phone, category, description)
		VALUES ('555', 'injury', 'Synthetic')`)
	require.ErrorContains(t, err, "reference")
}

func TestSubmitRollsBack(t *testing.T) {
	for _, table := range []string{"report_locations", "status_history"} {
		t.Run(table, func(t *testing.T) {
			db := newDB(t)
			exec(t, db, "ALTER TABLE "+table+" ADD CONSTRAINT forced CHECK (false)")
			w := send(Handler{DB: db}, auth.User{}, "POST", "/api/reports", validReport)
			require.Equal(t, http.StatusInternalServerError, w.Code)
			require.JSONEq(t, internalError, w.Body.String())
			for _, table := range []string{"emergency_reports", "report_locations", "status_history"} {
				require.Zero(t, count(t, db, table))
			}
		})
	}
}

func TestTrack(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	id := addReport(t, db, "pending", "injury", "", day)
	var reference string
	require.NoError(t, db.GetContext(t.Context(), &reference, "SELECT reference::text FROM emergency_reports"))

	w := send(h, auth.User{}, "GET", "/api/tracking/"+reference, "")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"reference":"`+reference+`","status":"pending",
		"created_at":"2026-10-01T12:00:00Z","updated_at":"2026-10-01T12:00:00Z"}`, w.Body.String())

	_, err := review(t.Context(), db, officer.ID, id, ReviewInput{Category: "injury", Priority: "low"})
	require.NoError(t, err)
	w = send(h, auth.User{}, "GET", "/api/tracking/"+strings.ToUpper(reference), "")
	require.Equal(t, http.StatusOK, w.Code)
	got := decode[Tracking](t, w.Body.String())
	require.Equal(t, "reviewed", got.Status)
	require.True(t, got.UpdatedAt.After(got.CreatedAt))
	require.Len(t, keys(t, w.Body.String()), 4)

	const unknown = "00000000-0000-4000-8000-000000000001"
	w = send(h, auth.User{}, "GET", "/api/tracking/"+unknown, "")
	require.Equal(t, http.StatusNotFound, w.Code)
	require.NotContains(t, w.Body.String(), unknown)
}

type listPage struct {
	Items []Summary
	Page  int
	Limit int
	Total int
}

func TestList(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	w := send(h, admin, "GET", "/api/reports", "")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"items":[],"page":1,"limit":20,"total":0}`, w.Body.String())

	const later = "2026-10-02 12:00:00+00"
	addReport(t, db, "pending", "injury", "", later)           // 1
	addReport(t, db, "pending", "other", "", day)              // 2
	addReport(t, db, "pending", "injury", "", day)             // 3
	addReport(t, db, "reviewed", "injury", "low", day)         // 4
	addReport(t, db, "reviewed", "injury", "critical", later)  // 5
	addReport(t, db, "reviewed", "other", "critical", day)     // 6
	addReport(t, db, "reviewed", "other", "critical", day)     // 7
	addReport(t, db, "reviewed", "injury", "medium", day)      // 8
	addReport(t, db, "reviewed", "injury", "high", later)      // 9
	addReport(t, db, "completed", "injury", "high", day)       // 10
	addReport(t, db, "completed", "injury", "critical", later) // 11
	addReport(t, db, "completed", "injury", "critical", day)   // 12

	for _, tc := range []struct {
		query string
		total int
		ids   []int64
	}{
		{"", 12, []int64{11, 9, 5, 1, 12, 10, 8, 7, 6, 4, 3, 2}},
		{"status=pending", 3, []int64{2, 3, 1}},
		{"status=reviewed", 6, []int64{6, 7, 5, 9, 8, 4}},
		{"status=completed", 3, []int64{11, 12, 10}},
		{"status=arrived", 0, []int64{}},
		{"category=other", 3, []int64{7, 6, 2}},
		{"priority=high", 2, []int64{9, 10}},
		{"status=reviewed&category=other&priority=critical", 2, []int64{6, 7}},
		{"status=pending&page=2&limit=2", 3, []int64{1}},
		{"page=3&limit=6", 12, []int64{}},
	} {
		w := send(h, officer, "GET", "/api/reports?"+tc.query, "")
		require.Equal(t, http.StatusOK, w.Code, tc.query)
		got := decode[listPage](t, w.Body.String())
		ids := []int64{}
		for _, item := range got.Items {
			ids = append(ids, item.ID)
		}
		require.Equal(t, tc.ids, ids, tc.query)
		require.Equal(t, tc.total, got.Total, tc.query)
	}

	var reference string
	require.NoError(t, db.GetContext(t.Context(), &reference, "SELECT reference::text FROM emergency_reports WHERE id = 2"))
	require.JSONEq(t, `{"items":[{"id":2,"reference":"`+reference+`","category":"other","status":"pending","priority":null,
		"created_at":"2026-10-01T12:00:00Z","updated_at":"2026-10-01T12:00:00Z"}],"page":1,"limit":1,"total":3}`,
		send(h, admin, "GET", "/api/reports?status=pending&limit=1", "").Body.String())
}

func TestDetail(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	id := addReport(t, db, "pending", "injury", "", day)
	var reference string
	require.NoError(t, db.GetContext(t.Context(), &reference, "SELECT reference::text FROM emergency_reports"))
	exec(t, db, `INSERT INTO status_history (report_id, status, changed_by, created_at) VALUES
		(1, 'reviewed', 2, '2026-10-01 13:00:00+00'), (1, 'pending', NULL, $1), (1, 'assigned', 2, '2026-10-01 13:00:00+00')`, day)
	const history = `"history":[
		{"status":"pending","changed_by":null,"created_at":"2026-10-01T12:00:00Z"},
		{"status":"reviewed","changed_by":2,"created_at":"2026-10-01T13:00:00Z"},
		{"status":"assigned","changed_by":2,"created_at":"2026-10-01T13:00:00Z"}]`
	base := `"id":1,"reference":"` + reference + `","category":"injury","contact_phone":"555-0100",
		"description":"Synthetic report","created_at":"2026-10-01T12:00:00Z","updated_at":"2026-10-01T12:00:00Z",
		"location":{"latitude":0,"longitude":10.5,"source":"manual","accuracy":null,"address":null},` + history
	path := fmt.Sprintf("/api/reports/%d", id)
	for _, user := range []auth.User{admin, officer} {
		w := send(h, user, "GET", path, "")
		require.Equal(t, http.StatusOK, w.Code)
		require.JSONEq(t, `{`+base+`,"status":"pending","priority":null,"reviewed_by":null,"reviewed_at":null,
			"active_assignment":null}`, w.Body.String())
	}

	exec(t, db, `UPDATE emergency_reports SET status = 'assigned', priority = 'high', reviewed_by = 2, reviewed_at = created_at`)
	exec(t, db, `INSERT INTO dispatch_assignments (report_id, ambulance_id, responder_id, assigned_by, status, assigned_at, ended_at)
		VALUES (1, 2, 1, 2, 'cancelled', $1, $1), (1, 1, 2, 2, 'active', $1, NULL)`, day)
	for _, user := range []auth.User{officer, medic} {
		w := send(h, user, "GET", path, "")
		require.Equal(t, http.StatusOK, w.Code)
		require.JSONEq(t, `{`+base+`,"status":"assigned","priority":"high","reviewed_by":2,"reviewed_at":"2026-10-01T12:00:00Z",
			"active_assignment":{"id":2,"report_id":1,"ambulance_id":1,"responder_id":2,"assigned_by":2,"status":"active",
				"assigned_at":"2026-10-01T12:00:00Z","ended_at":null,"report_status":"assigned",
				"unit_number":"U1","responder_name":"Medic A"}}`, w.Body.String())
	}
	require.Equal(t, http.StatusNotFound, send(h, officer, "GET", "/api/reports/99", "").Code)
}

func TestDetailParamedicAccess(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	addReport(t, db, "assigned", "injury", "high", day)
	addReport(t, db, "assigned", "injury", "high", day)
	check := func(user auth.User, report, status int) {
		t.Helper()
		require.Equal(t, status, send(h, user, "GET", fmt.Sprintf("/api/reports/%d", report), "").Code)
	}
	check(medic, 1, http.StatusNotFound)
	exec(t, db, `INSERT INTO dispatch_assignments (report_id, ambulance_id, responder_id, assigned_by, status)
		VALUES (1, 1, 2, 2, 'active')`)
	check(medic, 1, http.StatusOK)
	check(medic, 2, http.StatusNotFound)
	check(medic, 99, http.StatusNotFound)
	// User 2 is not profile 2.
	check(auth.User{ID: 2, Role: "paramedic"}, 1, http.StatusNotFound)
	check(medicB, 1, http.StatusNotFound)

	// Holding the vehicle grants nothing.
	exec(t, db, "UPDATE responder_profiles SET ambulance_id = NULL")
	exec(t, db, "UPDATE responder_profiles SET ambulance_id = 1 WHERE user_id = 5")
	check(medicB, 1, http.StatusNotFound)
	check(medic, 1, http.StatusOK)

	exec(t, db, "UPDATE dispatch_assignments SET status = 'cancelled', ended_at = now()")
	check(medic, 1, http.StatusNotFound)
	exec(t, db, `INSERT INTO dispatch_assignments (report_id, ambulance_id, responder_id, assigned_by, status)
		VALUES (1, 1, 1, 2, 'active')`)
	check(medic, 1, http.StatusNotFound)
	check(medicB, 1, http.StatusOK)
}

func TestReview(t *testing.T) {
	for _, category := range []string{"injury", "traffic_accident"} {
		t.Run(category, func(t *testing.T) {
			db := newDB(t)
			addReport(t, db, "pending", "injury", "", day)
			w := send(Handler{DB: db}, officer, "POST", "/api/reports/1/review", `{"category":"`+category+`","priority":"critical"}`)
			require.Equal(t, http.StatusOK, w.Code)
			require.ElementsMatch(t, []string{"id", "reference", "category", "status", "priority", "created_at", "updated_at"},
				keys(t, w.Body.String()))
			got := decode[Summary](t, w.Body.String())
			require.Equal(t, "reviewed", got.Status)
			require.Equal(t, category, got.Category)
			require.Equal(t, "critical", *got.Priority)
			require.Equal(t, time.UTC, got.UpdatedAt.Location())
			require.Equal(t, 1, count(t, db, `emergency_reports WHERE status = 'reviewed' AND category = $1 AND priority = 'critical'
				AND reviewed_by = 2 AND reviewed_at = updated_at AND updated_at > created_at`, category))
			require.Equal(t, 1, count(t, db, "status_history"))
			require.Equal(t, 1, count(t, db, "status_history WHERE report_id = 1 AND status = 'reviewed' AND changed_by = 2"))
			require.Equal(t, 1, count(t, db, "audit_logs"))
			require.Equal(t, 1, count(t, db, `audit_logs WHERE user_id = 2 AND action = 'report.review'
				AND entity_type = 'report' AND entity_id = 1`))
		})
	}
}

// snapshot captures every row a transition could change.
func snapshot(t *testing.T, db *sqlx.DB) string {
	t.Helper()
	var state string
	require.NoError(t, db.GetContext(t.Context(), &state, `SELECT concat(
		(SELECT json_agg(r ORDER BY id) FROM emergency_reports r), (SELECT json_agg(h ORDER BY id) FROM status_history h),
		(SELECT json_agg(a ORDER BY id) FROM audit_logs a), (SELECT json_agg(d ORDER BY id) FROM dispatch_assignments d))`))
	return state
}

func TestTransitionConflicts(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	const input = `{"category":"other","priority":"low"}`
	for _, status := range []string{"reviewed", "assigned", "en_route", "arrived", "completed", "cancelled"} {
		id := addReport(t, db, status, "injury", "high", day)
		before := snapshot(t, db)
		w := send(h, officer, "POST", fmt.Sprintf("/api/reports/%d/review", id), input)
		require.Equal(t, http.StatusConflict, w.Code, status)
		if status != "reviewed" {
			w = send(h, admin, "POST", fmt.Sprintf("/api/reports/%d/cancel", id), "")
			require.Equal(t, http.StatusConflict, w.Code, status)
		}
		require.Equal(t, before, snapshot(t, db), status)
	}
	require.Equal(t, http.StatusNotFound, send(h, officer, "POST", "/api/reports/99/review", input).Code)
	require.Equal(t, http.StatusNotFound, send(h, officer, "POST", "/api/reports/99/cancel", "").Code)
}

// race holds the report lock until both transitions are waiting for it.
func race(t *testing.T, db *sqlx.DB, first, second func(context.Context) error) []error {
	t.Helper()
	tx, err := db.BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = LockReport(t.Context(), tx, 1)
	require.NoError(t, err)

	results := make(chan error, 2)
	for _, transition := range []func(context.Context) error{first, second} {
		go func() { results <- transition(t.Context()) }()
	}
	require.Eventually(t, func() bool {
		return count(t, db, `pg_stat_activity WHERE datname = current_database()
			AND wait_event_type = 'Lock' AND query LIKE '%FOR UPDATE%'`) == 2
	}, 10*time.Second, 10*time.Millisecond)
	require.NoError(t, tx.Commit())
	return []error{<-results, <-results}
}

func TestConcurrentReviews(t *testing.T) {
	db := newDB(t)
	addReport(t, db, "pending", "injury", "", day)
	by := func(user auth.User) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := review(ctx, db, user.ID, 1, ReviewInput{Category: "injury", Priority: "high"})
			return err
		}
	}
	require.ElementsMatch(t, []error{nil, ErrConflict}, race(t, db, by(officer), by(officerB)))
	require.Equal(t, 1, count(t, db, "status_history"))
	require.Equal(t, 1, count(t, db, "audit_logs"))
	require.Equal(t, 1, count(t, db, `emergency_reports r JOIN status_history h ON h.report_id = r.id
		JOIN audit_logs a ON a.entity_id = r.id WHERE r.reviewed_by = h.changed_by AND h.changed_by = a.user_id`))
}

func TestHistoryFollowsLockOrder(t *testing.T) {
	db := newDB(t)
	addReport(t, db, "pending", "injury", "", day)
	// This transaction starts first but only gets the lock after the review commits.
	tx, err := db.BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(t.Context(), "SELECT 1")
	require.NoError(t, err)
	_, err = review(t.Context(), db, officer.ID, 1, ReviewInput{Category: "injury", Priority: "high"})
	require.NoError(t, err)
	reviewed, err := LockReport(t.Context(), tx, 1)
	require.NoError(t, err)
	cancelled, err := SetStatus(t.Context(), tx, 1, "cancelled", officer.ID)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	require.True(t, cancelled.UpdatedAt.After(reviewed.UpdatedAt))
	detail, err := reportDetail(t.Context(), db, 1, officer)
	require.NoError(t, err)
	require.Len(t, detail.History, 2)
	require.Equal(t, "reviewed", detail.History[0].Status)
	require.Equal(t, "cancelled", detail.History[1].Status)
}

func TestTransitionsRollBack(t *testing.T) {
	for _, table := range []string{"audit_logs", "status_history"} {
		t.Run(table, func(t *testing.T) {
			db := newDB(t)
			addReport(t, db, "pending", "injury", "", day)
			exec(t, db, "ALTER TABLE "+table+" ADD CONSTRAINT forced CHECK (false)")
			before := snapshot(t, db)
			for path, body := range map[string]string{"review": `{"category":"other","priority":"low"}`, "cancel": ""} {
				w := send(Handler{DB: db}, officer, "POST", "/api/reports/1/"+path, body)
				require.Equal(t, http.StatusInternalServerError, w.Code)
				require.JSONEq(t, internalError, w.Body.String())
			}
			require.Equal(t, before, snapshot(t, db))
		})
	}
}

func TestCancel(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	for _, tc := range []struct {
		user             auth.User
		status, priority string
	}{
		{officer, "pending", ""}, {admin, "pending", ""}, {officer, "reviewed", "high"}, {admin, "reviewed", "high"},
	} {
		id := addReport(t, db, tc.status, "injury", tc.priority, day)
		path := fmt.Sprintf("/api/reports/%d/cancel", id)
		w := send(h, tc.user, "POST", path, "")
		require.Equal(t, http.StatusOK, w.Code)
		got := decode[Summary](t, w.Body.String())
		require.Equal(t, "cancelled", got.Status)
		require.Equal(t, "injury", got.Category)
		require.True(t, got.UpdatedAt.After(got.CreatedAt))
		if tc.priority == "" {
			require.Equal(t, 1, count(t, db, "emergency_reports WHERE id = $1 AND num_nonnulls(priority, reviewed_by, reviewed_at) = 0", id))
		} else {
			require.Equal(t, 1, count(t, db, `emergency_reports WHERE id = $1 AND priority = 'high'
				AND reviewed_by = 2 AND reviewed_at = $2`, id, day))
		}
		require.Equal(t, http.StatusConflict, send(h, tc.user, "POST", path, "").Code)
		require.Equal(t, 1, count(t, db, "status_history WHERE report_id = $1", id))
		require.Equal(t, 1, count(t, db, "status_history WHERE report_id = $1 AND status = 'cancelled' AND changed_by = $2", id, tc.user.ID))
		require.Equal(t, 1, count(t, db, "audit_logs WHERE entity_id = $1", id))
		require.Equal(t, 1, count(t, db, `audit_logs WHERE entity_id = $1 AND user_id = $2
			AND action = 'report.cancel' AND entity_type = 'report'`, id, tc.user.ID))
	}
}

func TestMissingRecordsKeepErrNoRows(t *testing.T) {
	db := newDB(t)
	_, err := track(t.Context(), db, "00000000-0000-4000-8000-000000000001")
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = reportDetail(t.Context(), db, 1, admin)
	require.ErrorIs(t, err, sql.ErrNoRows)
	tx, err := db.BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = LockReport(t.Context(), tx, 1)
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = SetStatus(t.Context(), tx, 1, "cancelled", 1)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestUnexpectedErrorsAreGeneric(t *testing.T) {
	db := newDB(t)
	exec(t, db, "DROP TABLE emergency_reports CASCADE")
	for _, request := range [][3]string{
		{"POST", "/api/reports", validReport},
		{"GET", "/api/tracking/00000000-0000-4000-8000-000000000001", ""},
		{"GET", "/api/reports", ""},
		{"GET", "/api/reports/1", ""},
		{"POST", "/api/reports/1/review", `{"category":"other","priority":"low"}`},
		{"POST", "/api/reports/1/cancel", ""},
	} {
		w := send(Handler{DB: db}, officer, request[0], request[1], request[2])
		require.Equal(t, http.StatusInternalServerError, w.Code, request[1])
		require.JSONEq(t, internalError, w.Body.String())
	}
}

func TestAdminReview(t *testing.T) {
	db := newDB(t)
	addReport(t, db, "pending", "injury", "", day)
	const input = `{"category":"other","priority":"low"}`
	require.Equal(t, http.StatusOK, send(Handler{DB: db}, admin, "POST", "/api/reports/1/review", input).Code)
	require.Equal(t, 1, count(t, db, "emergency_reports WHERE status = 'reviewed' AND category = 'other' AND priority = 'low' AND reviewed_by = 1"))
	require.Equal(t, 1, count(t, db, "status_history WHERE status = 'reviewed' AND changed_by = 1"))
	require.Equal(t, 1, count(t, db, "audit_logs WHERE user_id = 1 AND action = 'report.review' AND entity_id = 1"))
	require.Equal(t, http.StatusConflict, send(Handler{DB: db}, admin, "POST", "/api/reports/1/review", input).Code)
}

func TestAdminUpdate(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	addReport(t, db, "pending", "injury", "", day)
	addReport(t, db, "reviewed", "injury", "low", day)

	w := send(h, admin, "PATCH", "/api/reports/1", `{"contact_phone":" 555-0199 ","description":" Corrected text ",
		"location":{"latitude":32.5,"longitude":13,"source":"manual","address":" New street "}}`)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "pending", decode[Summary](t, w.Body.String()).Status)
	require.Equal(t, 1, count(t, db, `emergency_reports WHERE id = 1 AND contact_phone = '555-0199' AND category = 'injury'
		AND description = 'Corrected text' AND priority IS NULL AND updated_at > created_at`))
	require.Equal(t, 1, count(t, db, `report_locations WHERE report_id = 1 AND latitude = 32.5 AND longitude = 13
		AND source = 'manual' AND address = 'New street'`))
	require.Equal(t, 1, count(t, db, "report_locations WHERE report_id = 2 AND latitude = 0 AND longitude = 10.5"))
	require.Equal(t, http.StatusConflict, send(h, admin, "PATCH", "/api/reports/1", `{"priority":"high"}`).Code)

	require.Equal(t, http.StatusOK, send(h, admin, "PATCH", "/api/reports/2", `{"category":"other","priority":"critical"}`).Code)
	require.Equal(t, 1, count(t, db, `emergency_reports WHERE id = 2 AND category = 'other' AND priority = 'critical'
		AND status = 'reviewed' AND reviewed_by = 2 AND description = 'Synthetic report'`))
	require.Zero(t, count(t, db, "status_history"))

	for _, status := range []string{"assigned", "en_route", "arrived"} {
		id := addReport(t, db, status, "injury", "low", day)
		require.Equal(t, http.StatusOK, send(h, admin, "PATCH", fmt.Sprintf("/api/reports/%d", id), `{"priority":"high"}`).Code, status)
	}
	for _, status := range []string{"completed", "cancelled"} {
		id := addReport(t, db, status, "injury", "low", day)
		require.Equal(t, http.StatusConflict, send(h, admin, "PATCH", fmt.Sprintf("/api/reports/%d", id), `{"priority":"high"}`).Code, status)
	}
	require.Equal(t, http.StatusNotFound, send(h, admin, "PATCH", "/api/reports/99", `{"category":"other"}`).Code)
	require.Equal(t, 5, count(t, db, "audit_logs WHERE user_id = 1 AND action = 'report.update' AND entity_type = 'report'"))
}
