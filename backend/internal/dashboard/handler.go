package dashboard

import (
	"net/http"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jmoiron/sqlx"
)

type Handler struct {
	DB *sqlx.DB
}

func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.CurrentUser(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required", nil)
		return
	}
	if user.Role != "admin" {
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "Access denied", nil)
		return
	}
	result, err := summary(r.Context(), h.DB)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}
