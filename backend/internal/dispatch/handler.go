package dispatch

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
	DB       *sqlx.DB
	Provider routeProvider
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireRole(w, r, "admin", "officer", "paramedic")
	if !ok {
		return
	}
	page, limit, err := httpx.ParsePagination(r)
	filters, valid := parseAssignmentFilters(r.URL.Query())
	if err != nil || !valid {
		writeError(w, errInvalid)
		return
	}
	items, total, err := listAssignments(r.Context(), h.DB, actor, filters, page, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "page": page, "limit": limit, "total": total})
}

func (h Handler) Candidates(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireRole(w, r, "admin", "officer"); !ok {
		return
	}
	reportID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, errInvalid)
		return
	}
	result, err := rankReportCandidates(r.Context(), h.DB, reportID, h.Provider)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h Handler) Assign(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireRole(w, r, "admin", "officer")
	if !ok {
		return
	}
	reportID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, errInvalid)
		return
	}
	var input assignInput
	if err := httpx.ReadJSON(w, r, &input); err != nil || input.AmbulanceID <= 0 {
		writeError(w, errInvalid)
		return
	}
	assignment, err := assign(r.Context(), h.DB, actor.ID, reportID, input.AmbulanceID)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, assignment)
}

func (h Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireRole(w, r, "admin", "officer")
	if !ok {
		return
	}
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, errInvalid)
		return
	}
	assignment, err := cancelAssignment(r.Context(), h.DB, actor.ID, id)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, assignment)
}

func (h Handler) Progress(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireRole(w, r, "paramedic")
	if !ok {
		return
	}
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, errInvalid)
		return
	}
	var input progressInput
	if err := httpx.ReadJSON(w, r, &input); err != nil {
		writeError(w, errInvalid)
		return
	}
	assignment, err := progress(r.Context(), h.DB, actor, id, input.Status)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, assignment)
}

func (h Handler) Route(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireRole(w, r, "admin", "officer", "paramedic")
	if !ok {
		return
	}
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, errInvalid)
		return
	}
	result, err := route(r.Context(), h.DB, actor, id, h.Provider)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func requireRole(w http.ResponseWriter, r *http.Request, roles ...string) (auth.User, bool) {
	actor, ok := auth.CurrentUser(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
		return auth.User{}, false
	}
	if !slices.Contains(roles, actor.Role) {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Access denied", nil)
		return auth.User{}, false
	}
	return actor, true
}

func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errInvalid
	}
	return id, nil
}

func parseAssignmentFilters(query url.Values) (assignmentFilters, bool) {
	var filters assignmentFilters
	for key, values := range query {
		if len(values) != 1 || values[0] == "" {
			return assignmentFilters{}, false
		}
		switch key {
		case "page", "limit":
		case "status":
			filters.Status = values[0]
		default:
			return assignmentFilters{}, false
		}
	}
	if filters.Status != "" && !slices.Contains([]string{"active", "completed", "cancelled"}, filters.Status) {
		return assignmentFilters{}, false
	}
	return filters, true
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errInvalid):
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", nil)
	case errors.Is(err, sql.ErrNoRows):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Resource not found", nil)
	case errors.Is(err, ErrConflict):
		httpx.WriteError(w, http.StatusConflict, "conflict", "Request conflicts with current state", nil)
	default:
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
	}
}
