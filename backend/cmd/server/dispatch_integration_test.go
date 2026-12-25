//go:build integration

package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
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

func TestDispatchRoutesAndUnavailableRoute(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	cfg := config.Config{AppOrigin: "http://localhost:8080"}
	handler := routes(cfg, db)
	var officerID, paramedicID, ambulanceID int64
	require.NoError(t, db.GetContext(ctx, &officerID, `INSERT INTO users
		(name, email, phone, password_hash, role) VALUES ('Officer', 'officer@example.test', '000', 'unused', 'officer') RETURNING id`))
	require.NoError(t, db.GetContext(ctx, &paramedicID, `INSERT INTO users
		(name, email, phone, password_hash, role) VALUES ('Paramedic', 'paramedic@example.test', '000', 'unused', 'paramedic') RETURNING id`))
	require.NoError(t, db.GetContext(ctx, &ambulanceID, `INSERT INTO ambulances
		(unit_number, plate_number, operational_status, latitude, longitude, location_updated_at)
		VALUES ('DEMO-01', 'DEMO-0001', 'operational', 32.8872, 13.1913, statement_timestamp()) RETURNING id`))
	_, err := db.ExecContext(ctx, `INSERT INTO responder_profiles (user_id, ambulance_id, duty_status)
		VALUES ($1, $2, 'on_duty')`, paramedicID, ambulanceID)
	require.NoError(t, err)
	officerToken := addSession(t, db, officerID, "a")
	paramedicToken := addSession(t, db, paramedicID, "b")

	call := func(method, path, body, token string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Origin", cfg.AppOrigin)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: "session", Value: token})
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	rec := call(http.MethodPost, "/api/reports", `{"contact_phone":"000","category":"injury","description":"Synthetic route test","location":{"latitude":32.89,"longitude":13.18,"source":"manual"}}`, "")
	require.Equal(t, http.StatusCreated, rec.Code)
	var submitted struct {
		Reference string `json:"reference"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &submitted))
	var reportID int64
	require.NoError(t, db.GetContext(ctx, &reportID, "SELECT id FROM emergency_reports WHERE reference = $1", submitted.Reference))
	rec = call(http.MethodPost, fmt.Sprintf("/api/reports/%d/review", reportID), `{"category":"injury","priority":"high"}`, officerToken)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = call(http.MethodGet, fmt.Sprintf("/api/reports/%d/candidates", reportID), "", officerToken)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var candidates struct {
		RankingMethod string `json:"ranking_method"`
		Candidates    []struct {
			AmbulanceID int64 `json:"ambulance_id"`
		} `json:"candidates"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &candidates))
	require.Equal(t, "distance", candidates.RankingMethod)
	require.Len(t, candidates.Candidates, 1)
	require.Equal(t, ambulanceID, candidates.Candidates[0].AmbulanceID)
	require.Equal(t, http.StatusForbidden, call(http.MethodGet, fmt.Sprintf("/api/reports/%d/candidates", reportID), "", paramedicToken).Code)
	rec = call(http.MethodPost, fmt.Sprintf("/api/reports/%d/assignments", reportID), fmt.Sprintf(`{"ambulance_id":%d}`, ambulanceID), officerToken)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var assignment struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &assignment))

	rec = call(http.MethodGet, "/api/assignments", "", paramedicToken)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var list struct {
		Total int `json:"total"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Equal(t, 1, list.Total)

	rec = call(http.MethodGet, fmt.Sprintf("/api/assignments/%d/route", assignment.ID), "", paramedicToken)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var route struct {
		Available       bool   `json:"available"`
		Reason          string `json:"reason"`
		OriginUpdatedAt string `json:"origin_updated_at"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &route))
	require.False(t, route.Available)
	require.Equal(t, "route_unavailable", route.Reason)
	require.NotEmpty(t, route.OriginUpdatedAt)

	rec = call(http.MethodPost, fmt.Sprintf("/api/assignments/%d/progress", assignment.ID), `{"status":"en_route"}`, paramedicToken)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"report_status":"en_route"`)
	require.Equal(t, http.StatusUnauthorized, call(http.MethodGet, "/api/assignments", "", "").Code)
}

func addSession(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, userID int64, tokenPrefix string) string {
	t.Helper()
	token := strings.Repeat(tokenPrefix, 64)
	tokenHash := fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
	_, err := db.ExecContext(t.Context(), `INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, now() + interval '1 hour')`, tokenHash, userID)
	require.NoError(t, err)
	return token
}
