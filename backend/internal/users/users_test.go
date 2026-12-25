package users

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/stretchr/testify/require"
)

func TestCreateInputNormalize(t *testing.T) {
	in := CreateInput{Name: "  Paramedic  ", Email: " MEDIC@EXAMPLE.ORG ", Phone: "+1 (555) 0100", Role: "paramedic"}
	require.Empty(t, in.normalize())
	require.Equal(t, "Paramedic", in.Name)
	require.Equal(t, "medic@example.org", in.Email)
	require.Equal(t, "+1 (555) 0100", in.Phone)

	for name, change := range map[string]func(*CreateInput){
		"short name":     func(in *CreateInput) { in.Name = "A" },
		"long name":      func(in *CreateInput) { in.Name = strings.Repeat("a", 101) },
		"NUL name":       func(in *CreateInput) { in.Name = "ab\x00c" },
		"invalid email":  func(in *CreateInput) { in.Email = "not-an-email" },
		"email display":  func(in *CreateInput) { in.Email = "Name <medic@example.org>" },
		"short phone":    func(in *CreateInput) { in.Phone = "12" },
		"phone no digit": func(in *CreateInput) { in.Phone = "---" },
		"letters phone":  func(in *CreateInput) { in.Phone = "123 ABC" },
		"bad role":       func(in *CreateInput) { in.Role = "dispatcher" },
	} {
		bad := CreateInput{Name: "Paramedic", Email: "medic@example.org", Phone: "555-0100", Role: "paramedic"}
		change(&bad)
		require.NotEmpty(t, bad.normalize(), name)
	}
}

func TestUpdateInputKeepsOmittedAndFalse(t *testing.T) {
	var in UpdateInput
	require.NoError(t, jsonDecode(`{"is_active":false}`, &in))
	require.Nil(t, in.Name)
	require.NotNil(t, in.IsActive)
	require.False(t, *in.IsActive)
	require.Empty(t, in.normalize())
}

func TestUpdateInputTracksAmbulanceNull(t *testing.T) {
	var omitted UpdateInput
	require.NoError(t, jsonDecode(`{"name":"Medic"}`, &omitted))
	require.False(t, omitted.ambulanceIDSet)

	var cleared UpdateInput
	require.NoError(t, jsonDecode(`{"ambulance_id":null}`, &cleared))
	require.True(t, cleared.ambulanceIDSet)
	require.Nil(t, cleared.AmbulanceID)
	require.Empty(t, cleared.normalize())

	var allocated UpdateInput
	require.NoError(t, jsonDecode(`{"ambulance_id":7}`, &allocated))
	require.True(t, allocated.ambulanceIDSet)
	require.Equal(t, int64(7), *allocated.AmbulanceID)
	require.Empty(t, allocated.normalize())

	for _, id := range []int64{0, -1} {
		in := UpdateInput{AmbulanceID: &id}
		require.NotEmpty(t, in.normalize())
	}
}

func TestUpdateInputRejectsNullUnknownAndWrongTypes(t *testing.T) {
	for _, body := range []string{
		`{"name":null}`, `{"name":"Medic","role":"officer"}`, `{"is_active":"false"}`, `[]`, `null`,
	} {
		var in UpdateInput
		require.Error(t, jsonDecode(body, &in), body)
	}
	var empty UpdateInput
	require.NotEmpty(t, empty.normalize())
}

func TestRequireAdmin(t *testing.T) {
	h := Handler{}
	for _, tc := range []struct {
		user auth.User
		want int
	}{{auth.User{}, http.StatusUnauthorized}, {auth.User{ID: 1, Role: "officer"}, http.StatusForbidden}} {
		r := httptest.NewRequest(http.MethodGet, "/api/users", nil)
		if tc.user.ID != 0 {
			r = r.WithContext(auth.WithUser(r.Context(), tc.user))
		}
		w := httptest.NewRecorder()
		h.List(w, r)
		require.Equal(t, tc.want, w.Code)
	}
}

func TestSetDutyRequiresParamedic(t *testing.T) {
	h := Handler{}
	for _, tc := range []struct {
		role string
		want int
	}{{"", http.StatusUnauthorized}, {"officer", http.StatusForbidden}} {
		r := httptest.NewRequest(http.MethodPut, "/api/responders/me/duty", strings.NewReader(`{"duty_status":"on_duty"}`))
		if tc.role != "" {
			r = r.WithContext(auth.WithUser(r.Context(), auth.User{ID: 1, Role: tc.role}))
		}
		w := httptest.NewRecorder()
		h.SetDuty(w, r)
		require.Equal(t, tc.want, w.Code)
	}
}

func TestPathID(t *testing.T) {
	for _, id := range []string{"", "0", "-1", "abc", "9223372036854775808"} {
		r := httptest.NewRequest(http.MethodPatch, "/api/users/"+id, nil)
		r.SetPathValue("id", id)
		_, err := pathID(r)
		require.ErrorIs(t, err, errInvalidInput, id)
	}
	r := httptest.NewRequest(http.MethodPatch, "/api/users/12", nil)
	r.SetPathValue("id", "12")
	id, err := pathID(r)
	require.NoError(t, err)
	require.Equal(t, int64(12), id)
}

func TestListRejectsInvalidFilters(t *testing.T) {
	h := Handler{}
	for _, path := range []string{
		"/api/users?role=dispatch", "/api/users?active=maybe", "/api/users?unknown=1", "/api/users?role=admin&role=officer",
	} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r = r.WithContext(auth.WithUser(r.Context(), auth.User{ID: 1, Role: "admin"}))
		w := httptest.NewRecorder()
		h.List(w, r)
		require.Equal(t, http.StatusBadRequest, w.Code, path)
	}
}

func jsonDecode(body string, dst any) error {
	r := httptest.NewRequest(http.MethodPatch, "/api/users/1", strings.NewReader(body))
	w := httptest.NewRecorder()
	return httpx.ReadJSON(w, r, dst)
}
