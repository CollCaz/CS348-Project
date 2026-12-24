package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jmoiron/sqlx"
)

type Handler struct {
	DB           *sqlx.DB
	CookieSecure bool
}

func (h Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := deleteSession(r.Context(), h.DB, SessionToken(r)); err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}
	setSessionCookie(w, "", time.Time{}, h.CookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := CurrentUser(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
		return
	}

	var input struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := httpx.ReadJSON(w, r, &input); err != nil || input.CurrentPassword == "" || !validPassword(input.NewPassword) {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", nil)
		return
	}

	err := changePassword(r.Context(), h.DB, user.ID, input.CurrentPassword, input.NewPassword)
	switch {
	case errors.Is(err, errCurrentPassword):
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", map[string]string{
			"current_password": "Incorrect password",
		})
	case errors.Is(err, sql.ErrNoRows):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
	case err != nil:
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
	default:
		setSessionCookie(w, "", time.Time{}, h.CookieSecure)
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
