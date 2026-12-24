package middleware

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jmoiron/sqlx"
)

// RequireSession allows any active staff member when no roles are specified.
func RequireSession(db *sqlx.DB, next http.Handler, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := auth.SessionUser(r.Context(), db, auth.SessionToken(r))
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
			return
		}
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, nil)
			return
		}
		if len(roles) > 0 && !slices.Contains(roles, user.Role) {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "Access denied", nil)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), user)))
	})
}
