package middleware

import (
	"net/http"
	"net/netip"
	"sync"
	"time"

	"github.com/CollCaz/CS348-Project/internal/httpx"
)

const maxClients = 1024

type limiter struct {
	mu     sync.Mutex
	limit  int
	reset  time.Time
	counts map[netip.Addr]int
}

func (l *limiter) allow(ip netip.Addr) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if !now.Before(l.reset) {
		l.counts = make(map[netip.Addr]int)
		l.reset = now.Add(time.Minute)
	}
	count, seen := l.counts[ip]
	if count >= l.limit || (!seen && len(l.counts) >= maxClients) {
		return false
	}
	l.counts[ip]++
	return true
}

// RateLimit gives each registered public action its own one-minute window.
func RateLimit(mux *http.ServeMux) http.Handler {
	limits := map[string]*limiter{
		"POST /api/auth/login":          {limit: 10},
		"POST /api/reports":             {limit: 10},
		"GET /api/tracking/{reference}": {limit: 60},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := mux.Handler(r)
		if l := limits[pattern]; l != nil {
			// Use the direct peer. Forwarded headers are untrusted in the demo.
			peer, _ := netip.ParseAddrPort(r.RemoteAddr)
			if !l.allow(peer.Addr().Unmap()) {
				r.Pattern = pattern
				httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "Too many requests", nil)
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
