package donations

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jmoiron/sqlx"
)

type Handler struct {
	DB *sqlx.DB
}

// List is public, so it only shows open requests and takes no status filter.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	for key := range r.URL.Query() {
		if key != "page" && key != "limit" {
			writeError(w, errInvalidInput)
			return
		}
	}
	h.list(w, r, "open")
}

func (h Handler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	status := ""
	for key, values := range r.URL.Query() {
		switch {
		case key == "page" || key == "limit":
		case key == "status" && len(values) == 1 && validStatus(values[0]):
			status = values[0]
		default:
			writeError(w, errInvalidInput)
			return
		}
	}
	h.list(w, r, status)
}

func (h Handler) list(w http.ResponseWriter, r *http.Request, status string) {
	page, limit, err := httpx.ParsePagination(r)
	if err != nil {
		writeError(w, errInvalidInput)
		return
	}
	items, total, err := listDonations(r.Context(), h.DB, status, page, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": page, "limit": limit, "total": total,
	})
}

func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	var in CreateInput
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		writeError(w, errInvalidInput)
		return
	}
	donation, err := createDonation(r.Context(), h.DB, user.ID, in)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, donation)
}

func (h Handler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, errInvalidInput)
		return
	}
	var in UpdateInput
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		writeError(w, errInvalidInput)
		return
	}
	donation, err := updateDonation(r.Context(), h.DB, user.ID, id, in)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, donation)
}

// requireAdmin writes the error response itself when access is denied.
func requireAdmin(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	user, ok := auth.CurrentUser(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
		return auth.User{}, false
	}
	if user.Role != "admin" {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Access denied", nil)
		return auth.User{}, false
	}
	return user, true
}

// writeError never exposes the underlying error.
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errInvalidInput):
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", nil)
	case errors.Is(err, sql.ErrNoRows):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Donation request not found", nil)
	default:
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
	}
}
