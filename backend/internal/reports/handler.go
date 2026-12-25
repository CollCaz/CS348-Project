package reports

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

func (h Handler) Submit(w http.ResponseWriter, r *http.Request) {
	var in SubmitInput
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		writeError(w, errInvalidInput)
		return
	}
	receipt, err := submit(r.Context(), h.DB, in)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, receipt)
}

func (h Handler) Track(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("reference")
	if !referencePattern.MatchString(reference) {
		writeError(w, errInvalidInput)
		return
	}
	tracking, err := track(r.Context(), h.DB, reference)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, tracking)
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireRole(w, r, "admin", "officer"); !ok {
		return
	}
	page, limit, err := httpx.ParsePagination(r)
	filters, ok := parseFilters(r.URL.Query())
	if err != nil || !ok || !filters.valid() {
		writeError(w, errInvalidInput)
		return
	}
	items, total, err := listReports(r.Context(), h.DB, filters, page, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": page, "limit": limit, "total": total,
	})
}

func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := requireRole(w, r, "admin", "officer", "paramedic")
	if !ok {
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	detail, err := reportDetail(r.Context(), h.DB, id, user)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, detail)
}

func (h Handler) Review(w http.ResponseWriter, r *http.Request) {
	user, ok := requireRole(w, r, "admin", "officer")
	if !ok {
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var in ReviewInput
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		writeError(w, errInvalidInput)
		return
	}
	summary, err := review(r.Context(), h.DB, user.ID, id, in)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}

func (h Handler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := requireRole(w, r, "admin")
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
	summary, err := update(r.Context(), h.DB, user.ID, id, in)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}

func (h Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	user, ok := requireRole(w, r, "admin", "officer")
	if !ok {
		return
	}
	id, err := pathID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	summary, err := cancel(r.Context(), h.DB, user.ID, id)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}

// requireRole writes the error response itself when access is denied.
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

// parseFilters rejects unknown, repeated and empty parameters.
func parseFilters(query url.Values) (Filters, bool) {
	var f Filters
	for key, values := range query {
		if len(values) != 1 || values[0] == "" {
			return Filters{}, false
		}
		switch key {
		case "page", "limit":
		case "status":
			f.Status = values[0]
		case "category":
			f.Category = values[0]
		case "priority":
			f.Priority = values[0]
		default:
			return Filters{}, false
		}
	}
	return f, true
}

// writeError never exposes the underlying error.
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errInvalidInput):
		httpx.WriteInvalid(w, err)
	case errors.Is(err, sql.ErrNoRows):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Report not found", nil)
	case errors.Is(err, ErrConflict):
		httpx.WriteError(w, http.StatusConflict, "conflict", "Request conflicts with an existing report", nil)
	default:
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
	}
}
