package auth

import (
	"context"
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

type StaffProfile struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Email     string          `json:"email"`
	Phone     string          `json:"phone"`
	Role      string          `json:"role"`
	IsActive  bool            `json:"is_active"`
	Responder *StaffResponder `json:"responder,omitempty"`
}

type StaffResponder struct {
	ID         int64              `json:"id"`
	DutyStatus string             `json:"duty_status"`
	Ambulance  *StaffAmbulanceRef `json:"ambulance"`
}

type StaffAmbulanceRef struct {
	ID         int64  `json:"id"`
	UnitNumber string `json:"unit_number"`
}

func staffProfile(ctx context.Context, q sqlx.QueryerContext, id int64) (StaffProfile, error) {
	var row struct {
		ID                  int64          `db:"id"`
		Name                string         `db:"name"`
		Email               string         `db:"email"`
		Phone               string         `db:"phone"`
		Role                string         `db:"role"`
		IsActive            bool           `db:"is_active"`
		ResponderID         sql.NullInt64  `db:"responder_id"`
		DutyStatus          sql.NullString `db:"duty_status"`
		AmbulanceID         sql.NullInt64  `db:"ambulance_id"`
		AmbulanceUnitNumber sql.NullString `db:"ambulance_unit_number"`
	}
	err := sqlx.GetContext(ctx, q, &row, `SELECT u.id, u.name, u.email, u.phone, u.role, u.is_active,
		p.id AS responder_id, p.duty_status, a.id AS ambulance_id, a.unit_number AS ambulance_unit_number
		FROM users u
		LEFT JOIN responder_profiles p ON p.user_id = u.id
		LEFT JOIN ambulances a ON a.id = p.ambulance_id
		WHERE u.id = $1`, id)
	if err != nil {
		return StaffProfile{}, err
	}
	profile := StaffProfile{
		ID: row.ID, Name: row.Name, Email: row.Email, Phone: row.Phone,
		Role: row.Role, IsActive: row.IsActive,
	}
	if row.ResponderID.Valid {
		responder := &StaffResponder{ID: row.ResponderID.Int64, DutyStatus: row.DutyStatus.String}
		if row.AmbulanceID.Valid {
			responder.Ambulance = &StaffAmbulanceRef{ID: row.AmbulanceID.Int64, UnitNumber: row.AmbulanceUnitNumber.String}
		}
		profile.Responder = responder
	}
	if profile.Role == "paramedic" && profile.Responder == nil {
		return StaffProfile{}, errors.New("paramedic responder profile missing")
	}
	return profile, nil
}

func (h Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := CurrentUser(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
		return
	}
	profile, err := staffProfile(r.Context(), h.DB, user.ID)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, profile)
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

	profile, err := staffProfile(r.Context(), tx, id)
	if err != nil {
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
	httpx.WriteJSON(w, http.StatusOK, profile)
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
