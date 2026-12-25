package reports

import (
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/middleware"
	"github.com/stretchr/testify/require"
)

const validReport = `{"contact_phone":"+1 (555) 010-0","category":"injury","description":"Synthetic injury",
	"location":{"latitude":0,"longitude":0,"source":"gps"}}`

func newMux(h Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/reports", h.Submit)
	mux.HandleFunc("GET /api/tracking/{reference}", h.Track)
	mux.HandleFunc("GET /api/reports", h.List)
	mux.HandleFunc("GET /api/reports/{id}", h.Get)
	mux.HandleFunc("PATCH /api/reports/{id}", h.Update)
	mux.HandleFunc("POST /api/reports/{id}/review", h.Review)
	mux.HandleFunc("POST /api/reports/{id}/cancel", h.Cancel)
	return mux
}

// send routes one request as the given user. A zero ID means no session.
func send(h Handler, user auth.User, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if user.ID != 0 {
		r = r.WithContext(auth.WithUser(r.Context(), user))
	}
	w := httptest.NewRecorder()
	newMux(h).ServeHTTP(w, r)
	return w
}

func ptr[T any](value T) *T { return &value }

func validInput() SubmitInput {
	return SubmitInput{
		ContactPhone: "555-0100", Category: "injury", Description: "Synthetic injury",
		Location: Location{Latitude: ptr(0.0), Longitude: ptr(0.0), Source: "gps"},
	}
}

func TestSubmitInputAccepts(t *testing.T) {
	for name, change := range map[string]func(*SubmitInput){
		"zero coordinates":    func(in *SubmitInput) {},
		"manual source":       func(in *SubmitInput) { in.Location.Source = "manual" },
		"upper bounds":        func(in *SubmitInput) { in.Location.Latitude, in.Location.Longitude = ptr(90.0), ptr(180.0) },
		"lower bounds":        func(in *SubmitInput) { in.Location.Latitude, in.Location.Longitude = ptr(-90.0), ptr(-180.0) },
		"zero accuracy":       func(in *SubmitInput) { in.Location.Accuracy = ptr(0.0) },
		"short phone":         func(in *SubmitInput) { in.ContactPhone = "191" },
		"long phone":          func(in *SubmitInput) { in.ContactPhone = "+" + strings.Repeat("1", 19) },
		"phone separators":    func(in *SubmitInput) { in.ContactPhone = "+1 (555) 01-0.0" },
		"short description":   func(in *SubmitInput) { in.Description = "حادثة" },
		"longest description": func(in *SubmitInput) { in.Description = strings.Repeat("é", 2000) },
		"longest address":     func(in *SubmitInput) { in.Location.Address = ptr(strings.Repeat("é", 300)) },
	} {
		in := validInput()
		change(&in)
		require.Empty(t, in.normalize(), name)
	}
}

func TestSubmitInputRejects(t *testing.T) {
	for name, change := range map[string]func(*SubmitInput){
		"missing phone":       func(in *SubmitInput) { in.ContactPhone = "" },
		"short phone":         func(in *SubmitInput) { in.ContactPhone = " 12 " },
		"long phone":          func(in *SubmitInput) { in.ContactPhone = strings.Repeat("1", 21) },
		"letters in phone":    func(in *SubmitInput) { in.ContactPhone = "555-CALL" },
		"inner plus":          func(in *SubmitInput) { in.ContactPhone = "555+0100" },
		"separators only":     func(in *SubmitInput) { in.ContactPhone = "-----" },
		"line break in phone": func(in *SubmitInput) { in.ContactPhone = "555\n0100" },
		"missing category":    func(in *SubmitInput) { in.Category = "" },
		"bad category":        func(in *SubmitInput) { in.Category = "fire" },
		"blank description":   func(in *SubmitInput) { in.Description = "          " },
		"short description":   func(in *SubmitInput) { in.Description = "  four  " },
		"long description":    func(in *SubmitInput) { in.Description = strings.Repeat("a", 2001) },
		"NUL in description":  func(in *SubmitInput) { in.Description = "Synthetic\x00" },
		"missing latitude":    func(in *SubmitInput) { in.Location.Latitude = nil },
		"missing longitude":   func(in *SubmitInput) { in.Location.Longitude = nil },
		"high latitude":       func(in *SubmitInput) { in.Location.Latitude = ptr(90.1) },
		"low latitude":        func(in *SubmitInput) { in.Location.Latitude = ptr(-90.1) },
		"high longitude":      func(in *SubmitInput) { in.Location.Longitude = ptr(180.1) },
		"low longitude":       func(in *SubmitInput) { in.Location.Longitude = ptr(-180.1) },
		"NaN latitude":        func(in *SubmitInput) { in.Location.Latitude = ptr(math.NaN()) },
		"infinite longitude":  func(in *SubmitInput) { in.Location.Longitude = ptr(math.Inf(1)) },
		"missing source":      func(in *SubmitInput) { in.Location.Source = "" },
		"bad source":          func(in *SubmitInput) { in.Location.Source = "ip" },
		"negative accuracy":   func(in *SubmitInput) { in.Location.Accuracy = ptr(-0.1) },
		"NaN accuracy":        func(in *SubmitInput) { in.Location.Accuracy = ptr(math.NaN()) },
		"infinite accuracy":   func(in *SubmitInput) { in.Location.Accuracy = ptr(math.Inf(1)) },
		"long address":        func(in *SubmitInput) { in.Location.Address = ptr(strings.Repeat("a", 301)) },
		"NUL in address":      func(in *SubmitInput) { in.Location.Address = ptr("a\x00b") },
	} {
		in := validInput()
		change(&in)
		require.NotEmpty(t, in.normalize(), name)
	}
}

func TestSubmitRejectsInvalidBodies(t *testing.T) {
	replace := func(old, replacement string) string {
		body := strings.Replace(validReport, old, replacement, 1)
		require.NotEqual(t, validReport, body)
		return body
	}
	for _, body := range []string{
		"", "null", "[]", "{", "{}", validReport + "{}", validReport + " extra",
		replace(`{"contact_phone"`, `{"reference":"00000000-0000-4000-8000-000000000001","contact_phone"`),
		replace(`{"contact_phone"`, `{"status":"reviewed","contact_phone"`),
		replace(`"source"`, `"speed":1,"source"`),
		replace(`"+1 (555) 010-0"`, `5550100`),
		replace(`"injury"`, `null`),
		replace(`"latitude":0,`, ``),
		replace(`"latitude":0`, `"latitude":null`),
		replace(`"latitude":0`, `"latitude":"0"`),
		replace(`"latitude":0`, `"latitude":1e999`),
		replace(`"latitude":0`, `"latitude":NaN`),
		replace(`{"latitude":0,"longitude":0,"source":"gps"}`, `null`),
		replace(`Synthetic injury`, strings.Repeat("a", 64<<10)),
	} {
		w := send(Handler{}, auth.User{}, "POST", "/api/reports", body)
		require.Equal(t, http.StatusBadRequest, w.Code, "%.200s", body)
		require.NotContains(t, w.Body.String(), "010-0")
	}
}

func TestTrackRejectsMalformedReferences(t *testing.T) {
	for _, reference := range []string{
		"1", "abc", "00000000-0000-4000-8000-00000000000", "00000000-0000-4000-8000-0000000000001",
		"00000000000040008000000000000001", "{00000000-0000-4000-8000-000000000001}",
		"g0000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000001%0A",
	} {
		w := send(Handler{}, auth.User{}, "GET", "/api/tracking/"+reference, "")
		require.Equal(t, http.StatusBadRequest, w.Code, reference)
		require.JSONEq(t, `{"error":{"code":"validation_error","message":"Invalid input"}}`, w.Body.String())
	}
}

func TestPublicRoutesAreRateLimited(t *testing.T) {
	handler := middleware.RateLimit(newMux(Handler{}))
	for _, tc := range []struct {
		method, path string
		limit        int
	}{{"POST", "/api/reports", 10}, {"GET", "/api/tracking/bad", 60}} {
		for i := range tc.limit + 1 {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			want := http.StatusBadRequest
			if i == tc.limit {
				want = http.StatusTooManyRequests
			}
			require.Equal(t, want, w.Code)
		}
	}
}

func TestStaffRoutesCheckRoles(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		denied       []string
	}{
		{"GET", "/api/reports", []string{"paramedic", "other"}},
		{"GET", "/api/reports/1", []string{"other"}},
		{"PATCH", "/api/reports/1", []string{"officer", "paramedic", "other"}},
		{"POST", "/api/reports/1/review", []string{"paramedic"}},
		{"POST", "/api/reports/1/cancel", []string{"paramedic"}},
	} {
		body := `{"category":"injury","priority":"high"}`
		require.Equal(t, http.StatusUnauthorized, send(Handler{}, auth.User{}, tc.method, tc.path, body).Code, tc.path)
		for _, role := range tc.denied {
			w := send(Handler{}, auth.User{ID: 1, Role: role}, tc.method, tc.path, body)
			require.Equal(t, http.StatusForbidden, w.Code, "%s %s", role, tc.path)
		}
	}
}

func TestStaffRoutesRejectInvalidInput(t *testing.T) {
	officer := auth.User{ID: 1, Role: "officer"}
	for _, id := range []string{"0", "-1", "abc", "1.5", "9223372036854775808"} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, officer, "GET", "/api/reports/"+id, "").Code, id)
		require.Equal(t, http.StatusBadRequest, send(Handler{}, officer, "POST", "/api/reports/"+id+"/cancel", "").Code, id)
		require.Equal(t, http.StatusBadRequest, send(Handler{}, officer, "POST", "/api/reports/"+id+"/review",
			`{"category":"injury","priority":"high"}`).Code, id)
	}
	for _, query := range []string{
		"page=0", "limit=0", "limit=101", "limit=x", "page=1&page=2", "page=%ZZ",
		"status=", "status=open", "status=pending&status=reviewed", "category=fire", "category=",
		"priority=urgent", "priority=", "priority=null", "user_id=1", "unknown=1",
	} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, officer, "GET", "/api/reports?"+query, "").Code, query)
	}
	for _, body := range []string{
		"", "{}", "[]", `{"category":"injury"}`, `{"priority":"high"}`,
		`{"category":"fire","priority":"high"}`, `{"category":"injury","priority":"urgent"}`,
		`{"category":"injury","priority":null}`, `{"category":"injury","priority":1}`,
		`{"category":"injury","priority":"high","reviewed_by":2}`, `{"category":"injury","priority":"high"}{}`,
	} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, officer, "POST", "/api/reports/1/review", body).Code, body)
	}
}

func TestSubmitNamesInvalidFields(t *testing.T) {
	w := send(Handler{}, auth.User{}, "POST", "/api/reports",
		`{"contact_phone":"abcd","category":"injury","description":"Synthetic","location":{"latitude":91,"longitude":0,"source":"manual"}}`)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.JSONEq(t, `{"error":{"code":"validation_error","message":"Invalid input","fields":{
		"contact_phone":"Use 3 to 20 characters with digits and ordinary phone separators",
		"location.latitude":"Use a number from -90 to 90"}}}`, w.Body.String())
}

func TestUpdateRejectsInvalidInput(t *testing.T) {
	admin := auth.User{ID: 1, Role: "admin"}
	require.Equal(t, http.StatusBadRequest, send(Handler{}, admin, "PATCH", "/api/reports/0", `{"category":"injury"}`).Code)
	for _, body := range []string{
		"", "{}", "[]", `{"category":null}`, `{"category":"fire"}`, `{"priority":"urgent"}`, `{"priority":""}`,
		`{"contact_phone":"abcd"}`, `{"description":"  four "}`, `{"status":"completed"}`, `{"reviewed_by":1}`,
		`{"location":{}}`, `{"location":{"latitude":91,"longitude":0,"source":"manual"}}`,
	} {
		require.Equal(t, http.StatusBadRequest, send(Handler{}, admin, "PATCH", "/api/reports/1", body).Code, body)
	}
}
