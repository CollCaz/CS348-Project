//go:build integration

package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/config"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestAuditLogs(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role) VALUES
		('Admin', 'admin@example.org', '123', 'unused', 'admin'),
		('Officer', 'officer@example.org', '456', 'unused', 'officer'),
		('Medic', 'medic@example.org', '789', 'unused', 'paramedic')`)
	require.NoError(t, err)
	admin, officer, medic := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)
	for i, token := range []string{admin, officer, medic} {
		_, err := db.ExecContext(ctx, `INSERT INTO sessions (user_id, token_hash, expires_at)
			VALUES ($1, $2, now() + interval '1 hour')`, i+1, fmt.Sprintf("%x", sha256.Sum256([]byte(token))))
		require.NoError(t, err)
	}

	handler := routes(config.Config{}, db)
	get := func(token, query string, status int) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/admin/audit-logs"+query, nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: "session", Value: token})
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		require.Equal(t, status, rec.Code, query)
		return rec.Body.String()
	}
	get("", "", http.StatusUnauthorized)
	get(officer, "", http.StatusForbidden)
	get(medic, "", http.StatusForbidden)
	require.JSONEq(t, `{"items":[],"page":1,"limit":20,"total":0}`, get(admin, "", http.StatusOK))

	_, err = db.ExecContext(ctx, `INSERT INTO audit_logs (user_id, action, entity_type, entity_id, created_at) VALUES
		(1, 'user.update', 'user', 3, '2026-10-01 14:00:00+02'),
		(2, 'report.review', 'report', 7, '2026-10-01 14:00:00+02'),
		(1, 'user.update', 'user', 2, '2026-09-01 12:00:00+00')`)
	require.NoError(t, err)
	const first = `{"id":2,"user_id":2,"action":"report.review","entity_type":"report","entity_id":7,"created_at":"2026-10-01T12:00:00Z"}`
	const second = `{"id":1,"user_id":1,"action":"user.update","entity_type":"user","entity_id":3,"created_at":"2026-10-01T12:00:00Z"}`
	require.JSONEq(t, `{"items":[`+first+`,`+second+`],"page":1,"limit":2,"total":3}`, get(admin, "?limit=2", http.StatusOK))
	require.JSONEq(t, `{"items":[],"page":4,"limit":1,"total":3}`, get(admin, "?page=4&limit=1", http.StatusOK))
	for _, query := range []string{"?user_id=2", "?action=report.review", "?entity_type=report", "?entity_id=7"} {
		require.JSONEq(t, `{"items":[`+first+`],"page":1,"limit":20,"total":1}`, get(admin, query, http.StatusOK))
	}
	require.JSONEq(t, `{"items":[`+second+`],"page":1,"limit":20,"total":1}`,
		get(admin, "?action=user.update&entity_type=user&entity_id=3", http.StatusOK))
	for _, query := range []string{"?user_id=0", "?user_id=1&user_id=2", "?unknown=value", "?limit=101", "?page=0", "?entity_id=-1", "?entity_id=abc", "?action=", "?action=%00", "?action=a&action=b"} {
		get(admin, query, http.StatusBadRequest)
	}
}
