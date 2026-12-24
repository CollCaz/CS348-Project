package auth

import (
	"net/http"
	"time"
)

const sessionCookieName = "session"

// SessionToken rejects missing or ambiguous session cookies.
func SessionToken(r *http.Request) string {
	cookies := r.CookiesNamed(sessionCookieName)
	if len(cookies) != 1 {
		return ""
	}
	return cookies[0].Value
}

// Use the session's database expiry on login and an empty token on logout.
func setSessionCookie(w http.ResponseWriter, token string, expires time.Time, secure bool) {
	cookie := &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires.UTC(),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
	if token == "" {
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(1, 0).UTC()
	}
	http.SetCookie(w, cookie)
}
