//go:build integration

package middleware

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestRequireSession(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	token := strings.Repeat("ab", 32)
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
	_, err := db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ('Officer', 'officer@example.org', '123', 'unused', 'officer')`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES (1, $1, now() + interval '1 hour')`, hash)
	require.NoError(t, err)

	check := func(value string, status int, roles ...string) {
		t.Helper()
		r := httptest.NewRequest("GET", "/", nil)
		if value != "" {
			r.AddCookie(&http.Cookie{Name: "session", Value: value})
		}
		w := httptest.NewRecorder()
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.StatusNoContent, status)
			user, ok := auth.CurrentUser(r.Context())
			require.True(t, ok)
			require.Equal(t, auth.User{ID: 1, Role: "officer"}, user)
			w.WriteHeader(http.StatusNoContent)
		})
		RequireSession(db, next, roles...).ServeHTTP(w, r)
		require.Equal(t, status, w.Code)
		_, ok := auth.CurrentUser(r.Context())
		require.False(t, ok)
		switch status {
		case 401:
			require.JSONEq(t, `{"error":{"code":"unauthenticated","message":"Sign in required"}}`, w.Body.String())
		case 403:
			require.JSONEq(t, `{"error":{"code":"forbidden","message":"Access denied"}}`, w.Body.String())
		case 500:
			require.JSONEq(t, `{"error":{"code":"internal_error","message":"Internal server error"}}`, w.Body.String())
		}
	}

	check("", 401)
	check("invalid", 401)
	check(hash, 401)
	check(token, 204)
	check(token, 204, "admin", "officer")
	check(token, 403, "admin")
	check(token, 403, "paramedic")

	_, err = db.ExecContext(ctx, "UPDATE users SET is_active = false")
	require.NoError(t, err)
	check(token, 401)
	_, err = db.ExecContext(ctx, "UPDATE users SET is_active = true")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE sessions SET expires_at = now()")
	require.NoError(t, err)
	check(token, 401)

	require.NoError(t, db.Close())
	check(token, 500)
}
