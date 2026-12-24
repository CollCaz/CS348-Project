package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLogRequests(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/tracking/{reference}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("private response"))
	})
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		panic("private database error")
	})
	handler := LogRequests(logger, Recover(mux))

	var lastID string
	for _, tc := range []struct {
		method, path, route string
		status              int
	}{
		{"GET", "/api/tracking/private-id?phone=private-phone", "GET /api/tracking/{reference}", 200},
		{"GET", "/private-path", "", 404},
		{"POST", "/api/auth/login", "POST /api/auth/login", 500},
	} {
		logs.Reset()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader("private body"))
		r.Header.Set("Authorization", "private credentials")
		r.Header.Set("Cookie", "session=private-token")
		r.Header.Set("X-Request-ID", "private supplied ID")
		handler.ServeHTTP(w, r)

		require.Equal(t, tc.status, w.Code)
		if tc.status == 500 {
			require.JSONEq(t, `{"error":{"code":"internal_error","message":"Internal server error"}}`, w.Body.String())
		}
		id := w.Header().Get("X-Request-ID")
		require.NotEmpty(t, id)
		require.NotEqual(t, lastID, id)
		lastID = id
		require.NotContains(t, logs.String(), "private")
		var entry map[string]any
		require.NoError(t, json.Unmarshal(logs.Bytes(), &entry))
		require.Equal(t, id, entry["request_id"])
		require.Equal(t, tc.method, entry["method"])
		require.Equal(t, tc.route, entry["route"])
		require.EqualValues(t, tc.status, entry["status"])
		require.Contains(t, entry, "duration")
	}
}

func TestRecoverAbortsPartialResponses(t *testing.T) {
	handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("partial"))
		panic("private details")
	}))
	w := httptest.NewRecorder()
	require.PanicsWithValue(t, http.ErrAbortHandler, func() {
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	})
	require.Equal(t, "partial", w.Body.String())
}

func TestRequireOrigin(t *testing.T) {
	const origin = "http://localhost:8080"
	handler := RequireOrigin(origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		method  string
		origins []string
		status  int
	}{
		{"GET", nil, 204},
		{"HEAD", nil, 204},
		{"OPTIONS", nil, 204},
		{"POST", []string{origin}, 204},
		{"POST", nil, 403},
		{"POST", []string{origin, origin}, 403},
		{"PUT", []string{"null"}, 403},
		{"PATCH", []string{"https://localhost:8080"}, 403},
		{"DELETE", []string{origin + ".example.com"}, 403},
	} {
		r := httptest.NewRequest(tc.method, "/api/auth/login", nil)
		r.Header["Origin"] = tc.origins
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		require.Equal(t, tc.status, w.Code, "%s %v", tc.method, tc.origins)
		require.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
		if tc.status == 403 {
			require.JSONEq(t, `{"error":{"code":"invalid_origin","message":"Invalid origin"}}`, w.Body.String())
		}
	}
}
