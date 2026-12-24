//go:build integration

package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CollCaz/CS348-Project/internal/config"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestHealthRoute(t *testing.T) {
	handler := routes(config.Config{}, testutil.NewDB(t))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.NotEmpty(t, rec.Header().Get("X-Request-ID"))
}

func TestLogout(t *testing.T) {
	db := testutil.NewDB(t)
	cfg := config.Config{AppOrigin: "http://localhost:8080", CookieSecure: true}
	handler := routes(cfg, db)
	_, err := db.ExecContext(t.Context(), `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ('Officer', 'officer@example.org', '123', 'unused', 'officer')`)
	require.NoError(t, err)
	token := strings.Repeat("a", 64)
	_, err = db.ExecContext(t.Context(), `INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, 1, now() + interval '1 hour'), ($2, 1, now() + interval '1 hour')`,
		fmt.Sprintf("%x", sha256.Sum256([]byte(token))), strings.Repeat("b", 64))
	require.NoError(t, err)

	logout := func(origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
		req.Header.Set("Origin", origin)
		req.AddCookie(&http.Cookie{Name: "session", Value: token})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	require.Equal(t, http.StatusForbidden, logout("https://other.example").Code)
	rec := logout(cfg.AppOrigin)
	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Empty(t, rec.Body.String())
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, "session", cookies[0].Name)
	require.Empty(t, cookies[0].Value)
	require.True(t, cookies[0].Secure)
	require.Negative(t, cookies[0].MaxAge)
	require.True(t, cookies[0].Expires.Before(time.Now()))
	require.Equal(t, http.StatusUnauthorized, logout(cfg.AppOrigin).Code)
	var count int
	require.NoError(t, db.GetContext(t.Context(), &count, "SELECT count(*) FROM sessions"))
	require.Equal(t, 1, count)
}
