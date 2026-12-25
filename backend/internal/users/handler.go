package users

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jmoiron/sqlx"
)

type Handler struct {
	DB *sqlx.DB
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	page, limit, err := httpx.ParsePagination(r)
	role, active, ok := parseFilters(r.URL.Query())
	if err != nil || !ok {
		writeError(w, errInvalidInput)
		return
	}
	items, total, err := listUsers(r.Context(), h.DB, role, active, page, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": page, "limit": limit, "total": total,
	})
}

func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	var in CreateInput
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		writeError(w, errInvalidInput)
		return
	}
	user, err := createUser(r.Context(), h.DB, actor.ID, in)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, user)
}

func (h Handler) Update(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var in UpdateInput
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		writeError(w, errInvalidInput)
		return
	}
	user, err := updateUser(r.Context(), h.DB, actor.ID, id, in)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, user)
}

func (h Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var in ResetPasswordInput
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		writeError(w, errInvalidInput)
		return
	}
	if err := resetPassword(r.Context(), h.DB, actor.ID, id, in.NewPassword); err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, struct{}{})
}

func (h Handler) SetDuty(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireRole(w, r, "paramedic")
	if !ok {
		return
	}
	var in DutyInput
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		writeError(w, errInvalidInput)
		return
	}
	responder, err := setDuty(r.Context(), h.DB, actor.ID, in)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, responder)
}

func requireAdmin(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	return requireRole(w, r, "admin")
}

func requireRole(w http.ResponseWriter, r *http.Request, roles ...string) (auth.User, bool) {
	user, ok := auth.CurrentUser(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
		return auth.User{}, false
	}
	if !slices.Contains(roles, user.Role) {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Access denied", nil)
		return auth.User{}, false
	}
	return user, true
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errInvalidInput
	}
	return id, nil
}

func parseFilters(query url.Values) (string, *bool, bool) {
	var role string
	var active *bool
	for key, values := range query {
		if len(values) != 1 || values[0] == "" {
			return "", nil, false
		}
		switch key {
		case "page", "limit":
		case "role":
			role = values[0]
			if !slices.Contains(roles, role) {
				return "", nil, false
			}
		case "active":
			value, err := strconv.ParseBool(values[0])
			if err != nil {
				return "", nil, false
			}
			active = &value
		default:
			return "", nil, false
		}
	}
	return role, active, true
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errInvalidInput):
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", nil)
	case errors.Is(err, errAmbulanceNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Ambulance not found", nil)
	case errors.Is(err, sql.ErrNoRows):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "User not found", nil)
	case errors.Is(err, ErrConflict):
		httpx.WriteError(w, http.StatusConflict, "conflict", "Request conflicts with the current state", nil)
	default:
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
	}
}
