//go:build integration

package donations

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

var (
	admin  = auth.User{ID: 1, Role: "admin"}
	adminB = auth.User{ID: 2, Role: "admin"}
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

// newDB creates two admins and requests 1 to 4. Request 2 is closed and 1 to 3 share a time.
func newDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db := testutil.NewDB(t)
	exec(t, db, `INSERT INTO users (name, email, phone, password_hash, role) VALUES
		('Admin A', 'a@example.org', '100', 'unused', 'admin'), ('Admin B', 'b@example.org', '101', 'unused', 'admin')`)
	exec(t, db, `INSERT INTO blood_donation_requests (blood_group, hospital, contact_phone, description, status, created_by, created_at) VALUES
		('A+', 'Demo', '555', 'Synthetic', 'open', 1, '2026-10-01 14:00:00+02'),
		('A+', 'Demo', '555', 'Synthetic', 'closed', 1, '2026-10-01 14:00:00+02'),
		('A+', 'Demo', '555', 'Synthetic', 'open', 1, '2026-10-01 14:00:00+02'),
		('A+', 'Demo', '555', 'Synthetic', 'open', 1, '2026-10-02 14:00:00+02')`)
	return db
}

func item(id, status, day string) string {
	return `{"id":` + id + `,"blood_group":"A+","hospital":"Demo","contact_phone":"555","description":"Synthetic",
		"status":"` + status + `","created_at":"2026-10-0` + day + `T12:00:00Z"}`
}

func TestLists(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	one, two, three, four := item("1", "open", "1"), item("2", "closed", "1"), item("3", "open", "1"), item("4", "open", "2")
	for _, tc := range []struct {
		user       auth.User
		path, want string
	}{
		{auth.User{}, "/api/donations", `{"items":[` + four + `,` + three + `,` + one + `],"page":1,"limit":20,"total":3}`},
		{auth.User{}, "/api/donations?page=2&limit=2", `{"items":[` + one + `],"page":2,"limit":2,"total":3}`},
		{auth.User{}, "/api/donations?page=9", `{"items":[],"page":9,"limit":20,"total":3}`},
		{admin, "/api/admin/donations", `{"items":[` + four + `,` + three + `,` + two + `,` + one + `],"page":1,"limit":20,"total":4}`},
		{admin, "/api/admin/donations?status=closed", `{"items":[` + two + `],"page":1,"limit":20,"total":1}`},
		{admin, "/api/admin/donations?status=open&limit=1", `{"items":[` + four + `],"page":1,"limit":1,"total":3}`},
	} {
		w := send(h, tc.user, "GET", tc.path, "")
		require.Equal(t, http.StatusOK, w.Code, tc.path)
		require.JSONEq(t, tc.want, w.Body.String(), tc.path)
	}
}

func TestCreate(t *testing.T) {
	db := newDB(t)
	w := send(Handler{DB: db}, adminB, "POST", "/api/donations",
		`{"blood_group":" O- ","hospital":" New Hospital ","contact_phone":" 555-0100 ","description":" Synthetic request "}`)
	require.Equal(t, http.StatusCreated, w.Code)
	var got map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Regexp(t, "Z$", got["created_at"])
	delete(got, "created_at")
	require.Equal(t, map[string]any{"id": 5.0, "blood_group": "O-", "hospital": "New Hospital", "contact_phone": "555-0100",
		"description": "Synthetic request", "status": "open"}, got)
	require.Equal(t, 1, count(t, db, "blood_donation_requests WHERE id = 5 AND created_by = 2 AND created_at > now() - interval '1 minute'"))
	require.Equal(t, 1, count(t, db, "audit_logs"))
	require.Equal(t, 1, count(t, db, `audit_logs WHERE user_id = 2 AND action = 'donation.create' AND entity_type = 'donation' AND entity_id = 5`))
}

func TestUpdate(t *testing.T) {
	db := newDB(t)
	h := Handler{DB: db}
	w := send(h, adminB, "PATCH", "/api/donations/1", `{"hospital":" Changed "}`)
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"id":1,"blood_group":"A+","hospital":"Changed","contact_phone":"555","description":"Synthetic",
		"status":"open","created_at":"2026-10-01T12:00:00Z"}`, w.Body.String())
	require.Equal(t, 1, count(t, db, "blood_donation_requests WHERE hospital = 'Changed'"))
	require.Equal(t, 4, count(t, db, "blood_donation_requests WHERE created_by = 1"))
	require.Equal(t, 1, count(t, db, `audit_logs WHERE user_id = 2 AND action = 'donation.update' AND entity_type = 'donation' AND entity_id = 1`))

	require.Equal(t, http.StatusOK, send(h, admin, "PATCH", "/api/donations/1",
		`{"status":"closed","blood_group":"B-","contact_phone":"777","description":"Updated text"}`).Code)
	require.Equal(t, 1, count(t, db, `blood_donation_requests WHERE id = 1 AND status = 'closed' AND blood_group = 'B-'
		AND contact_phone = '777' AND description = 'Updated text' AND hospital = 'Changed'`))
	require.NotContains(t, send(h, auth.User{}, "GET", "/api/donations", "").Body.String(), "Changed")
	require.Contains(t, send(h, admin, "GET", "/api/admin/donations", "").Body.String(), "Changed")
	require.Equal(t, http.StatusOK, send(h, admin, "PATCH", "/api/donations/1", `{"status":"open"}`).Code)
	require.Equal(t, http.StatusNotFound, send(h, admin, "PATCH", "/api/donations/99", `{"status":"closed"}`).Code)
	require.Equal(t, 3, count(t, db, "audit_logs"))
}

func TestWritesRollBack(t *testing.T) {
	db := newDB(t)
	exec(t, db, "ALTER TABLE audit_logs ADD CONSTRAINT forced CHECK (false)")
	for path, method := range map[string]string{"/api/donations": "POST", "/api/donations/1": "PATCH"} {
		w := send(Handler{DB: db}, admin, method, path, validDonation)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		require.JSONEq(t, `{"error":{"code":"internal_error","message":"Internal server error"}}`, w.Body.String())
	}
	require.Equal(t, 4, count(t, db, "blood_donation_requests WHERE hospital = 'Demo'"))
	require.Equal(t, 4, count(t, db, "blood_donation_requests"))
}
