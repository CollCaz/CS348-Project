package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jmoiron/sqlx"
)

type Handler struct {
	DB           *sqlx.DB
	CookieSecure bool
	SessionTTL   time.Duration
}

func (h Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.ReadJSON(w, r, &input); err != nil ||
		strings.TrimSpace(input.Email) == "" || input.Password == "" {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", nil)
		return
	}

	tx, err := h.DB.BeginTxx(r.Context(), nil)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}
	defer tx.Rollback()

	id, err := authenticate(r.Context(), tx, input.Email, input.Password)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password", nil)
		return
	}
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}

	var user struct {
		ID     int64  `db:"id" json:"id"`
		Name   string `db:"name" json:"name"`
		Email  string `db:"email" json:"email"`
		Phone  string `db:"phone" json:"phone"`
		Role   string `db:"role" json:"role"`
		Active bool   `db:"is_active" json:"is_active"`
	}
	if err := tx.GetContext(r.Context(), &user,
		"SELECT id, name, email, phone, role, is_active FROM users WHERE id = $1", id); err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}
	token, expires, err := createSession(r.Context(), tx, id, h.SessionTTL)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}

	setSessionCookie(w, token, expires, h.CookieSecure)
	httpx.WriteJSON(w, http.StatusOK, user)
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
