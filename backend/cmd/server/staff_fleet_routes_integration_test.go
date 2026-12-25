//go:build integration

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/config"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestStaffAndFleetRoutes(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	ids := make(map[string]int64)
	tokens := make(map[string]string)
	for i, role := range []string{"admin", "officer", "paramedic"} {
		var id int64
		require.NoError(t, db.GetContext(ctx, &id, `INSERT INTO users
			(name, email, phone, password_hash, role) VALUES ($1, $2, '555-0100', 'unused', $3) RETURNING id`,
			role, role+"@example.org", role))
		ids[role] = id
		token := fmt.Sprintf("%064x", i+1)
		tokens[role] = token
		_, err := db.ExecContext(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at)
			VALUES ($1, $2, now() + interval '1 hour')`, fmt.Sprintf("%x", sha256.Sum256([]byte(token))), ids[role])
		require.NoError(t, err)
	}
	_, err := db.ExecContext(ctx, "INSERT INTO responder_profiles (user_id) VALUES ($1)", ids["paramedic"])
	require.NoError(t, err)

	cfg := config.Config{AppOrigin: "http://localhost:8080"}
	handler := routes(cfg, db)
	call := func(role, method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Origin", cfg.AppOrigin)
		req.AddCookie(&http.Cookie{Name: "session", Value: tokens[role]})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	require.Equal(t, http.StatusOK, call("admin", http.MethodGet, "/api/users", "").Code)
	require.Equal(t, http.StatusForbidden, call("officer", http.MethodGet, "/api/users", "").Code)
	require.Equal(t, http.StatusOK, call("officer", http.MethodGet, "/api/ambulances", "").Code)
	require.Equal(t, http.StatusForbidden, call("officer", http.MethodPost, "/api/ambulances",
		`{"unit_number":"UNIT-1","plate_number":"PLATE-1"}`).Code)

	created := call("admin", http.MethodPost, "/api/ambulances", `{"unit_number":"UNIT-1","plate_number":"PLATE-1"}`)
	require.Equal(t, http.StatusCreated, created.Code)
	var ambulance struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &ambulance))
	require.Greater(t, ambulance.ID, int64(0))
	require.Equal(t, http.StatusOK, call("admin", http.MethodPatch, fmt.Sprintf("/api/ambulances/%d", ambulance.ID),
		`{"unit_number":"UNIT-2"}`).Code)
	require.Equal(t, http.StatusForbidden, call("officer", http.MethodPut,
		fmt.Sprintf("/api/ambulances/%d/location", ambulance.ID), `{"latitude":0,"longitude":0}`).Code)
	require.Equal(t, http.StatusOK, call("admin", http.MethodPut,
		fmt.Sprintf("/api/ambulances/%d/location", ambulance.ID), `{"latitude":0,"longitude":0}`).Code)
	require.Equal(t, http.StatusOK, call("admin", http.MethodPatch, fmt.Sprintf("/api/users/%d", ids["paramedic"]),
		fmt.Sprintf(`{"ambulance_id":%d}`, ambulance.ID)).Code)
	require.Equal(t, http.StatusOK, call("paramedic", http.MethodPut, "/api/responders/me/duty",
		`{"duty_status":"on_duty"}`).Code)
	require.Equal(t, http.StatusOK, call("paramedic", http.MethodPut,
		fmt.Sprintf("/api/ambulances/%d/location", ambulance.ID), `{"latitude":32.9,"longitude":13.2}`).Code)
	require.Equal(t, http.StatusOK, call("admin", http.MethodPost,
		fmt.Sprintf("/api/users/%d/reset-password", ids["officer"]), `{"new_password":"new password"}`).Code)
	require.Equal(t, http.StatusCreated, call("admin", http.MethodPost, "/api/users",
		`{"name":"New Officer","email":"new@example.org","phone":"555-0101","password":"test password","role":"officer"}`).Code)
}
