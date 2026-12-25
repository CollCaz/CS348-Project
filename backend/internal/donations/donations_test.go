package donations

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/stretchr/testify/require"
)

const validDonation = `{"blood_group":"O-","hospital":"Demo Hospital","contact_phone":"555-0100","description":"Synthetic request"}`

// send routes one request as the given user. A zero ID means no session.
func send(h Handler, user auth.User, method, path, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/donations", h.List)
	mux.HandleFunc("GET /api/admin/donations", h.ListAdmin)
	mux.HandleFunc("POST /api/donations", h.Create)
	mux.HandleFunc("PATCH /api/donations/{id}", h.Update)
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if user.ID != 0 {
		r = r.WithContext(auth.WithUser(r.Context(), user))
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func TestAdminAccess(t *testing.T) {
	for path, method := range map[string]string{"/api/admin/donations": "GET", "/api/donations": "POST", "/api/donations/1": "PATCH"} {
		require.Equal(t, http.StatusUnauthorized, send(Handler{}, auth.User{}, method, path, validDonation).Code, path)
		for _, role := range []string{"officer", "paramedic"} {
			require.Equal(t, http.StatusForbidden, send(Handler{}, auth.User{ID: 2, Role: role}, method, path, validDonation).Code, path)
		}
	}
}

func TestCreateInput(t *testing.T) {
	valid := CreateInput{BloodGroup: "A+", Hospital: "H", ContactPhone: "191", Description: "12345"}
	for _, group := range []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"} {
		in := valid
		in.BloodGroup = " " + group + " "
		require.Empty(t, in.normalize(), group)
		require.Equal(t, group, in.BloodGroup)
	}
	for name, tc := range map[string]struct {
		change func(*CreateInput)
		want   bool
	}{
		"longest hospital":    {func(in *CreateInput) { in.Hospital = strings.Repeat("é", 150) }, true},
		"long hospital":       {func(in *CreateInput) { in.Hospital = strings.Repeat("a", 151) }, false},
		"blank hospital":      {func(in *CreateInput) { in.Hospital = "  " }, false},
		"NUL in hospital":     {func(in *CreateInput) { in.Hospital = "a\x00" }, false},
		"longest description": {func(in *CreateInput) { in.Description = strings.Repeat("é", 2000) }, true},
		"long description":    {func(in *CreateInput) { in.Description = strings.Repeat("a", 2001) }, false},
		"short description":   {func(in *CreateInput) { in.Description = " 1234 " }, false},
		"phone separators":    {func(in *CreateInput) { in.ContactPhone = " +1 (555) 01-0.0 " }, true},
		"short phone":         {func(in *CreateInput) { in.ContactPhone = "19" }, false},
		"long phone":          {func(in *CreateInput) { in.ContactPhone = strings.Repeat("1", 21) }, false},
		"letters in phone":    {func(in *CreateInput) { in.ContactPhone = "555-CALL" }, false},
		"no digits":           {func(in *CreateInput) { in.ContactPhone = "----" }, false},
		"bad group":           {func(in *CreateInput) { in.BloodGroup = "C+" }, false},
		"lowercase group":     {func(in *CreateInput) { in.BloodGroup = "a+" }, false},
		"missing group":       {func(in *CreateInput) { in.BloodGroup = "" }, false},
	} {
		in := valid
		tc.change(&in)
		require.Equal(t, tc.want, len(in.normalize()) == 0, name)
	}
}

func TestRejectsInvalidInput(t *testing.T) {
	admin := auth.User{ID: 1, Role: "admin"}
	for _, query := range []string{"page=0", "limit=101", "page=%ZZ", "status=closed", "status=open", "unknown=1"} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, auth.User{}, "GET", "/api/donations?"+query, "").Code, query)
	}
	for _, query := range []string{"page=0", "limit=101", "status=", "status=all", "status=open&status=closed", "unknown=1"} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, admin, "GET", "/api/admin/donations?"+query, "").Code, query)
	}
	for _, body := range []string{
		"", "{}", "[]", validDonation + "{}",
		strings.Replace(validDonation, `{`, `{"status":"closed",`, 1),
		strings.Replace(validDonation, `{`, `{"created_by":2,`, 1),
		strings.Replace(validDonation, `{`, `{"created_at":"2026-01-01T00:00:00Z",`, 1),
		strings.Replace(validDonation, `"O-"`, `null`, 1),
		strings.Replace(validDonation, `"555-0100"`, `555`, 1),
		strings.Replace(validDonation, `Synthetic`, strings.Repeat("a", 64<<10), 1),
	} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, admin, "POST", "/api/donations", body).Code, "%.100s", body)
	}
	for _, body := range []string{
		"", "{}", `{"blood_group":null}`, `{"hospital":null}`, `{"contact_phone":null}`, `{"description":null}`, `{"status":null}`,
		`{"status":"all"}`, `{"status":""}`, `{"blood_group":"C+"}`, `{"hospital":" "}`, `{"contact_phone":"x"}`, `{"description":"1234"}`,
		`{"created_by":2}`, `{"id":2}`, `{"hospital":7}`,
	} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, admin, "PATCH", "/api/donations/1", body).Code, body)
	}
	for _, id := range []string{"0", "-1", "abc", "9223372036854775808"} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, admin, "PATCH", "/api/donations/"+id, `{"status":"closed"}`).Code, id)
	}
}
