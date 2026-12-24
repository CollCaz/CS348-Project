package notifications

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jmoiron/sqlx"
)

type Handler struct {
	DB *sqlx.DB
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.CurrentUser(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
		return
	}
	page, limit, err := httpx.ParsePagination(r)
	unread, ok := parseUnread(r.URL.Query())
	if err != nil || !ok {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", nil)
		return
	}

	items, total, err := listNotifications(r.Context(), h.DB, user.ID, unread, page, limit)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": page, "limit": limit, "total": total,
	})
}

func (h Handler) MarkRead(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.CurrentUser(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", nil)
		return
	}

	n, err := markRead(r.Context(), h.DB, user.ID, id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Notification not found", nil)
		return
	}
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, n)
}

// parseUnread returns nil when the filter is omitted and rejects unknown parameters.
func parseUnread(query url.Values) (*bool, bool) {
	var unread *bool
	for key, values := range query {
		switch key {
		case "page", "limit":
		case "unread":
			if len(values) != 1 || (values[0] != "true" && values[0] != "false") {
				return nil, false
			}
			value := values[0] == "true"
			unread = &value
		default:
			return nil, false
		}
	}
	return unread, true
}
