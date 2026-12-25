//go:build integration

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/config"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestReportAndNotificationRoutes(t *testing.T) {
	db := testutil.NewDB(t)
	cfg := config.Config{AppOrigin: "http://localhost:8080"}
	handler := routes(cfg, db)

	req := httptest.NewRequest(http.MethodPost, "/api/reports", strings.NewReader(
		`{"contact_phone":"555-0100","category":"injury","description":"Synthetic incident","location":{"latitude":0,"longitude":0,"source":"manual"}}`))
	req.Header.Set("Origin", cfg.AppOrigin)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	var receipt struct {
		Reference string `json:"reference"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &receipt))
	require.NotEmpty(t, receipt.Reference)

	req = httptest.NewRequest(http.MethodGet, "/api/tracking/"+receipt.Reference, nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	var tracking struct {
		Reference string `json:"reference"`
		Status    string `json:"status"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tracking))
	require.Equal(t, receipt.Reference, tracking.Reference)
	require.Equal(t, "pending", tracking.Status)
	require.Len(t, decodeKeys(t, rec.Body.Bytes()), 4)

	for _, path := range []string{"/api/auth/me", "/api/reports", "/api/notifications", "/api/notifications/1/read"} {
		method := http.MethodGet
		if strings.HasSuffix(path, "/read") {
			method = http.MethodPatch
		}
		req = httptest.NewRequest(method, path, nil)
		req.Header.Set("Origin", cfg.AppOrigin)
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		require.Equal(t, http.StatusUnauthorized, rec.Code, path)
	}
}

func decodeKeys(t *testing.T, body []byte) map[string]json.RawMessage {
	t.Helper()
	var value map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body, &value))
	return value
}
