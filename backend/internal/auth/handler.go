package auth

import (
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
