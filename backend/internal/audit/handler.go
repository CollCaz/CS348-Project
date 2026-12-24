package audit

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jmoiron/sqlx"
)

func List(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, limit, err := httpx.ParsePagination(r)
		f, ok := parseFilters(r.URL.Query())
		if err != nil || !ok {
			httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Invalid input", nil)
			return
		}

		items, total, err := list(r.Context(), db, f, page, limit)
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, nil)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"items": items, "page": page, "limit": limit, "total": total,
		})
	}
}

func parseFilters(query url.Values) (filters, bool) {
	var f filters
	for key, values := range query {
		if len(values) != 1 {
			return filters{}, false
		}
		value := strings.TrimSpace(values[0])
		if value == "" || strings.ContainsRune(value, 0) {
			return filters{}, false
		}
		switch key {
		case "page", "limit":
			continue
		case "user_id", "entity_id":
			id, err := strconv.ParseInt(value, 10, 64)
			if err != nil || id <= 0 {
				return filters{}, false
			}
			if key == "user_id" {
				f.actorID = id
			} else {
				f.entityID = id
			}
		case "action":
			f.action = value
		case "entity_type":
			f.entityType = value
		default:
			return filters{}, false
		}
	}
	return f, true
}
