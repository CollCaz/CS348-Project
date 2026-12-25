//go:build integration

package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestStaffProfileAndMe(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role) VALUES
		('Officer', 'officer@example.org', '111', 'unused', 'officer'),
		('Paramedic', 'medic@example.org', '222', 'unused', 'paramedic')`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO ambulances (unit_number, plate_number, operational_status)
		VALUES ('001', 'SYN-1', 'operational')`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO responder_profiles (user_id, ambulance_id, duty_status)
		VALUES (2, 1, 'on_duty')`)
	require.NoError(t, err)

	lookup := func(_ context.Context, _ sqlx.ExtContext, _ int64) (StaffResponder, error) {
		return StaffResponder{
			ID: 1, DutyStatus: "on_duty", Ambulance: &StaffAmbulanceRef{ID: 1, UnitNumber: "001"},
		}, nil
	}
	officer, err := staffProfile(ctx, db, 1, lookup)
	require.NoError(t, err)
	require.Equal(t, StaffProfile{
		ID: 1, Name: "Officer", Email: "officer@example.org", Phone: "111", Role: "officer", IsActive: true,
	}, officer)

	paramedic, err := staffProfile(ctx, db, 2, lookup)
	require.NoError(t, err)
	require.Equal(t, &StaffResponder{
		ID: 1, DutyStatus: "on_duty", Ambulance: &StaffAmbulanceRef{ID: 1, UnitNumber: "001"},
	}, paramedic.Responder)

	withUser := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	withUser = withUser.WithContext(WithUser(withUser.Context(), User{ID: 2, Role: "paramedic"}))
	recorder := httptest.NewRecorder()
	(Handler{DB: db, ResponderLookup: lookup}).Me(recorder, withUser)
	require.Equal(t, http.StatusOK, recorder.Code)
	var response StaffProfile
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(t, paramedic, response)

	withoutUser := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	recorder = httptest.NewRecorder()
	(Handler{DB: db}).Me(recorder, withoutUser)
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
	require.JSONEq(t, `{"error":{"code":"unauthenticated","message":"Sign in required"}}`, recorder.Body.String())
}

func TestStaffProfileRequiresParamedicProfile(t *testing.T) {
	db := testutil.NewDB(t)
	_, err := db.ExecContext(t.Context(), `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ('Paramedic', 'medic@example.org', '222', 'unused', 'paramedic')`)
	require.NoError(t, err)
	_, err = staffProfile(t.Context(), db, 1, nil)
	require.Error(t, err)
}
