package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	var dbErr error
	handler := routes("http://localhost:8080", func(ctx context.Context) error {
		_, bounded := ctx.Deadline()
		require.True(t, bounded)
		return dbErr
	})
	check := func(status int, body string) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
		require.Equal(t, status, rec.Code)
		require.NotEmpty(t, rec.Header().Get("X-Request-ID"))
		require.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		require.JSONEq(t, body, rec.Body.String())
	}

	check(http.StatusOK, `{"status":"ok"}`)
	dbErr = errors.New("sensitive database details")
	check(http.StatusServiceUnavailable, `{"error":{"code":"service_unavailable","message":"Service not ready"}}`)
	dbErr = nil
	check(http.StatusOK, `{"status":"ok"}`)
}
