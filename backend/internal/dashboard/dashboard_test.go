package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/stretchr/testify/require"
)

// get requests the dashboard as the given user. A zero ID means no session.
func get(h Handler, user auth.User) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "/api/admin/dashboard", nil)
	if user.ID != 0 {
		r = r.WithContext(auth.WithUser(r.Context(), user))
	}
	w := httptest.NewRecorder()
	h.Get(w, r)
	return w
}

func TestAccess(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, get(Handler{}, auth.User{}).Code)
	for _, role := range []string{"officer", "paramedic"} {
		require.Equal(t, http.StatusForbidden, get(Handler{}, auth.User{ID: 1, Role: role}).Code)
	}
}
