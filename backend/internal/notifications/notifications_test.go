package notifications

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/stretchr/testify/require"
)

// send routes one request as the given user. A zero ID means no session.
func send(h Handler, user auth.User, method, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/notifications", h.List)
	mux.HandleFunc("PATCH /api/notifications/{id}/read", h.MarkRead)
	r := httptest.NewRequest(method, path, nil)
	if user.ID != 0 {
		r = r.WithContext(auth.WithUser(r.Context(), user))
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func TestRequiresSession(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, send(Handler{}, auth.User{}, "GET", "/api/notifications").Code)
	require.Equal(t, http.StatusUnauthorized, send(Handler{}, auth.User{}, "PATCH", "/api/notifications/1/read").Code)
}

func TestListRejectsInvalidQueries(t *testing.T) {
	for _, query := range []string{
		"page=0", "page=x", "limit=0", "limit=101", "limit=1&limit=2", "page=%ZZ",
		"unread=", "unread=1", "unread=TRUE", "unread=null", "unread=true&unread=true", "unread=true&unread=false",
		"user_id=1", "owner_id=2", "other=1",
	} {
		w := send(Handler{}, auth.User{ID: 1, Role: "admin"}, "GET", "/api/notifications?"+query)
		require.Equal(t, http.StatusBadRequest, w.Code, query)
	}
}

func TestMarkReadRejectsInvalidIDs(t *testing.T) {
	for _, id := range []string{"0", "-1", "abc", "1.5", "9223372036854775808", "%20"} {
		w := send(Handler{}, auth.User{ID: 1, Role: "officer"}, "PATCH", "/api/notifications/"+id+"/read")
		require.Equal(t, http.StatusBadRequest, w.Code, id)
	}
}
