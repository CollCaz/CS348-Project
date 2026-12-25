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

	"github.com/CollCaz/CS348-Project/internal/auth"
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

func TestLogin(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	cfg := config.Config{AppOrigin: "http://localhost:8080", SessionTTL: time.Hour, CookieSecure: true}
	hash, err := auth.HashPassword(" test password ")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO users (name,email,phone,password_hash,role,is_active) VALUES
		('Officer','officer@example.org','123',$1,'officer',true),
		('Inactive','inactive@example.org','456',$1,'admin',false)`, hash)
	require.NoError(t, err)
	handler := routes(cfg, db)
	login := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
		req.Header.Set("Origin", cfg.AppOrigin)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	for _, body := range []string{`{`, `{"email":"officer@example.org"}`, `{"email":"officer@example.org","password":"x","id":1}`} {
		require.Equal(t, http.StatusBadRequest, login(body).Code)
	}
	for _, body := range []string{
		`{"email":"missing@example.org","password":" test password "}`,
		`{"email":"inactive@example.org","password":" test password "}`,
		`{"email":"officer@example.org","password":"wrong password"}`,
	} {
		rec := login(body)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.JSONEq(t, `{"error":{"code":"invalid_credentials","message":"Invalid email or password"}}`, rec.Body.String())
	}
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"OFFICER@example.org","password":" test password "}`))
	req.Header.Set("Origin", cfg.AppOrigin)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"id":1,"name":"Officer","email":"officer@example.org","phone":"123","role":"officer","is_active":true}`, rec.Body.String())
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	require.NotEmpty(t, cookies[0].Value)
	require.True(t, cookies[0].HttpOnly)
	require.True(t, cookies[0].Secure)
	me := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	me.AddCookie(cookies[0])
	meRecorder := httptest.NewRecorder()
	handler.ServeHTTP(meRecorder, me)
	require.Equal(t, http.StatusOK, meRecorder.Code)
	require.JSONEq(t, `{"id":1,"name":"Officer","email":"officer@example.org","phone":"123","role":"officer","is_active":true}`, meRecorder.Body.String())
	var count int
	require.NoError(t, db.GetContext(ctx, &count, "SELECT count(*) FROM sessions"))
	require.Equal(t, 1, count)
}

func TestParamedicMeIncludesAllocation(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	hash, err := auth.HashPassword("test password")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ('Medic', 'medic@example.org', '123', $1, 'paramedic')`, hash)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO ambulances (unit_number, plate_number)
		VALUES ('UNIT-1', 'PLATE-1')`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO responder_profiles (user_id, ambulance_id, duty_status)
		VALUES (1, 1, 'on_duty')`)
	require.NoError(t, err)

	cfg := config.Config{AppOrigin: "http://localhost:8080", SessionTTL: time.Hour}
	handler := routes(cfg, db)
	login := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"medic@example.org","password":"test password"}`))
	login.Header.Set("Origin", cfg.AppOrigin)
	loginRecorder := httptest.NewRecorder()
	handler.ServeHTTP(loginRecorder, login)
	require.Equal(t, http.StatusOK, loginRecorder.Code)
	const profile = `{"id":1,"name":"Medic","email":"medic@example.org","phone":"123","role":"paramedic","is_active":true,
		"responder":{"id":1,"duty_status":"on_duty","ambulance":{"id":1,"unit_number":"UNIT-1"}}}`
	require.JSONEq(t, profile, loginRecorder.Body.String())
	cookies := loginRecorder.Result().Cookies()
	require.Len(t, cookies, 1)

	me := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	me.AddCookie(cookies[0])
	meRecorder := httptest.NewRecorder()
	handler.ServeHTTP(meRecorder, me)
	require.Equal(t, http.StatusOK, meRecorder.Code)
	require.JSONEq(t, profile, meRecorder.Body.String())
}

func TestChangePasswordRoute(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	cfg := config.Config{AppOrigin: "http://localhost:8080", CookieSecure: true}
	handler := routes(cfg, db)
	hash, err := auth.HashPassword("test password")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ('Medic', 'medic@example.org', '123', $1, 'paramedic')`, hash)
	require.NoError(t, err)
	token := strings.Repeat("a", 64)
	_, err = db.ExecContext(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, 1, now() + interval '1 hour')`, fmt.Sprintf("%x", sha256.Sum256([]byte(token))))
	require.NoError(t, err)

	post := func(origin, session, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/auth/change-password", strings.NewReader(body))
		req.Header.Set("Origin", origin)
		if session != "" {
			req.AddCookie(&http.Cookie{Name: "session", Value: session})
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		require.Equal(t, status, rec.Code)
		if status != http.StatusOK {
			require.Empty(t, rec.Header().Get("Set-Cookie"))
			require.NotContains(t, rec.Body.String(), "test password")
		}
		return rec
	}

	const valid = `{"current_password":"test password","new_password":"new password"}`
	post(cfg.AppOrigin, "", valid, http.StatusUnauthorized)
	post("https://other.example", token, valid, http.StatusForbidden)
	for _, body := range []string{
		`{`,
		`{"new_password":"new password"}`,
		`{"current_password":"test password","new_password":"short"}`,
		`{"current_password":"test password","new_password":"new password","user_id":2}`,
		`{"current_password":"wrong password","new_password":"new password"}`,
	} {
		post(cfg.AppOrigin, token, body, http.StatusBadRequest)
	}

	rec := post(cfg.AppOrigin, token, valid, http.StatusOK)
	require.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, "session", cookies[0].Name)
	require.Empty(t, cookies[0].Value)
	require.Negative(t, cookies[0].MaxAge)
	require.True(t, cookies[0].Secure)
	post(cfg.AppOrigin, token, valid, http.StatusUnauthorized)
}
