//go:build integration

package dashboard

import (
	"net/http"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/ambulances"
	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

var admin = auth.User{ID: 1, Role: "admin"}

func exec(t *testing.T, db *sqlx.DB, query string) {
	t.Helper()
	_, err := db.ExecContext(t.Context(), query)
	require.NoError(t, err)
}

func TestEmptyDashboard(t *testing.T) {
	db := testutil.NewDB(t)
	w := get(Handler{DB: db}, admin)
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{
		"reports":{"pending":0,"reviewed":0,"assigned":0,"en_route":0,"arrived":0,"completed":0,"cancelled":0},
		"fleet":{"total":0,"operational":0,"out_of_service":0,"available":0,"active_assignments":0}}`, w.Body.String())
}

func TestDashboardCounts(t *testing.T) {
	db := testutil.NewDB(t)
	// Users 2 to 8 are paramedics with vehicles 1 to 7. Vehicle 8 is unallocated.
	exec(t, db, `INSERT INTO users (name, email, phone, password_hash, role)
		SELECT 'User ' || n, n || '@example.org', '555', 'unused', CASE n WHEN 1 THEN 'admin' ELSE 'paramedic' END FROM generate_series(1, 8) n`)
	exec(t, db, `INSERT INTO ambulances (unit_number, plate_number, latitude, longitude, location_updated_at)
		SELECT 'U' || n, 'P' || n, 1, 1, now() FROM generate_series(1, 8) n`)
	exec(t, db, `INSERT INTO responder_profiles (user_id, ambulance_id, duty_status) SELECT n + 1, n, 'on_duty' FROM generate_series(1, 7) n`)
	exec(t, db, "UPDATE ambulances SET operational_status = 'out_of_service' WHERE id = 3")
	exec(t, db, "UPDATE responder_profiles SET duty_status = 'off_duty' WHERE ambulance_id = 4")
	exec(t, db, "UPDATE users SET is_active = false WHERE id = 6")
	exec(t, db, "UPDATE ambulances SET latitude = NULL, longitude = NULL, location_updated_at = NULL WHERE id = 6")

	exec(t, db, `INSERT INTO emergency_reports (reference, contact_phone, category, description, status, priority, reviewed_by, reviewed_at)
		SELECT gen_random_uuid(), '555', 'injury', 'Synthetic', s.status, CASE WHEN s.status <> 'pending' THEN 'low' END,
			CASE WHEN s.status <> 'pending' THEN 1 END, CASE WHEN s.status <> 'pending' THEN now() END
		FROM (VALUES ('pending', 1), ('reviewed', 2), ('assigned', 3), ('en_route', 4), ('arrived', 5), ('completed', 6), ('cancelled', 7)) s(status, n),
			generate_series(1, s.n)`)
	exec(t, db, `INSERT INTO status_history (report_id, status) SELECT 1, 'pending' FROM generate_series(1, 5)`)
	exec(t, db, `INSERT INTO status_history (report_id, status) VALUES (2, 'pending'), (2, 'reviewed'), (2, 'cancelled')`)
	// Vehicle 1 only has history. Vehicle 2 is busy and so is vehicle 7 through its responder.
	exec(t, db, `INSERT INTO dispatch_assignments (report_id, ambulance_id, responder_id, assigned_by, status, ended_at) VALUES
		(1, 1, 1, 1, 'completed', now()), (2, 1, 1, 1, 'cancelled', now()), (3, 1, 1, 1, 'completed', now()),
		(4, 2, 2, 1, 'active', NULL), (5, 8, 7, 1, 'active', NULL)`)

	w := get(Handler{DB: db}, admin)
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{
		"reports":{"pending":1,"reviewed":2,"assigned":3,"en_route":4,"arrived":5,"completed":6,"cancelled":7},
		"fleet":{"total":8,"operational":7,"out_of_service":1,"available":1,"active_assignments":2}}`, w.Body.String())
	eligible, err := ambulances.Eligible(t.Context(), db)
	require.NoError(t, err)
	require.Len(t, eligible, 1)
	require.Equal(t, int64(1), eligible[0].ID)
}

func TestFailureReturnsNoPartialResults(t *testing.T) {
	for _, table := range []string{"emergency_reports", "ambulances", "responder_profiles"} {
		db := testutil.NewDB(t)
		exec(t, db, "DROP TABLE "+table+" CASCADE")
		w := get(Handler{DB: db}, admin)
		require.Equal(t, http.StatusInternalServerError, w.Code, table)
		require.JSONEq(t, `{"error":{"code":"internal_error","message":"Internal server error"}}`, w.Body.String())
	}
}
