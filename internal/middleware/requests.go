package middleware

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"time"

	"github.com/CollCaz/CS348-Project/internal/httpx"
)

// Logging and recovery both need to know whether a response has started.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func trackResponse(w http.ResponseWriter) *responseWriter {
	if rw, ok := w.(*responseWriter); ok {
		return rw
	}
	return &responseWriter{ResponseWriter: w}
}

func (w *responseWriter) WriteHeader(status int) {
	if w.status == 0 && status >= 200 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(data)
}

func LogRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := rand.Text()
		w.Header().Set("X-Request-ID", id)
		rw := trackResponse(w)
		defer func() {
			status := rw.status
			if status == 0 {
				status = http.StatusOK
			}
			// The URL can contain a private tracking reference.
			logger.Info("request", "request_id", id, "method", r.Method,
				"route", r.Pattern, "status", status, "duration", time.Since(start))
		}()
		next.ServeHTTP(rw, r)
	})
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := trackResponse(w)
		defer func() {
			if p := recover(); p != nil {
				// Never append an error to a partial response or log the panic value.
				if p == http.ErrAbortHandler || rw.status != 0 {
					panic(http.ErrAbortHandler)
				}
				httpx.WriteJSON(rw, http.StatusInternalServerError, nil)
			}
		}()
		next.ServeHTTP(rw, r)
	})
}

func RequireOrigin(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			values := r.Header.Values("Origin")
			if len(values) != 1 || values[0] != origin {
				httpx.WriteError(w, http.StatusForbidden, "invalid_origin", "Invalid origin", nil)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
