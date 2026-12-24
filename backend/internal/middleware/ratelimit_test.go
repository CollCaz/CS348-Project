package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRateLimit(t *testing.T) {
	mux := http.NewServeMux()
	for _, pattern := range []string{
		"POST /api/auth/login", "POST /api/reports", "GET /api/tracking/{reference}", "GET /api/reports",
	} {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	}
	handler := RateLimit(mux)
	forwarded := 0
	request := func(method, path, peer string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.RemoteAddr = peer
		forwarded++
		r.Header.Set("X-Forwarded-For", "198.51.100."+strconv.Itoa(forwarded))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}

	for _, tc := range []struct {
		method, path string
		limit        int
	}{
		{"POST", "/api/auth/login", 10},
		{"POST", "/api/reports", 10},
		{"GET", "/api/tracking/first", 60},
	} {
		for i := range tc.limit {
			w := request(tc.method, tc.path, "192.0.2.1:"+strconv.Itoa(1000+i))
			require.Equal(t, http.StatusNoContent, w.Code)
		}
		w := request(tc.method, tc.path, "192.0.2.1:2000")
		require.Equal(t, http.StatusTooManyRequests, w.Code)
		require.JSONEq(t, `{"error":{"code":"rate_limited","message":"Too many requests"}}`, w.Body.String())
		require.Equal(t, http.StatusNoContent, request(tc.method, tc.path, "192.0.2.2:2000").Code)
	}
	require.Equal(t, http.StatusTooManyRequests, request("GET", "/api/tracking/second", "192.0.2.1:3000").Code)
	for range 100 {
		require.Equal(t, http.StatusNoContent, request("GET", "/api/reports", "192.0.2.1:3000").Code)
	}
}

func TestRateLimitBoundsAndReset(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := limiter{limit: 2}
		first := netip.MustParseAddr("2001:db8::1")
		ip := first
		for range maxClients {
			require.True(t, l.allow(ip))
			ip = ip.Next()
		}
		require.False(t, l.allow(ip))
		require.True(t, l.allow(first))
		require.False(t, l.allow(first))

		time.Sleep(time.Minute)
		require.True(t, l.allow(ip))
		require.True(t, l.allow(first))
	})
}
