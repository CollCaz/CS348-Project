package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSessionCookie(t *testing.T) {
	token := strings.Repeat("ab", 32)
	expires := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	for _, secure := range []bool{false, true} {
		w := httptest.NewRecorder()
		setSessionCookie(w, token, expires, secure)
		setSessionCookie(w, "", time.Time{}, secure)
		cookies := w.Result().Cookies()
		require.Len(t, cookies, 2)
		for _, c := range cookies {
			require.Equal(t, "session", c.Name)
			require.Equal(t, "/", c.Path)
			require.True(t, c.HttpOnly)
			require.Equal(t, secure, c.Secure)
			require.Equal(t, http.SameSiteLaxMode, c.SameSite)
		}
		require.Equal(t, token, cookies[0].Value)
		require.Equal(t, expires, cookies[0].Expires)
		require.Empty(t, cookies[1].Value)
		require.Negative(t, cookies[1].MaxAge)
		require.True(t, cookies[1].Expires.Before(time.Now()))

		r := httptest.NewRequest("GET", "/", nil)
		require.Empty(t, SessionToken(r))
		r.AddCookie(cookies[0])
		require.Equal(t, token, SessionToken(r))
		r.AddCookie(cookies[0])
		require.Empty(t, SessionToken(r))
	}
}
