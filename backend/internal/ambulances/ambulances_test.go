package ambulances

import (
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/stretchr/testify/require"
)

func TestCreateInputNormalize(t *testing.T) {
	in := CreateInput{UnitNumber: " 001 ", PlateNumber: " PLATE-1 "}
	require.True(t, in.normalize())
	require.Equal(t, "001", in.UnitNumber)
	require.Equal(t, "PLATE-1", in.PlateNumber)
	require.Equal(t, "operational", *in.OperationalStatus)

	status := " out_of_service "
	in = CreateInput{UnitNumber: "002", PlateNumber: "PLATE-2", OperationalStatus: &status}
	require.True(t, in.normalize())
	require.Equal(t, "out_of_service", *in.OperationalStatus)

	for name, change := range map[string]func(*CreateInput){
		"blank unit":     func(in *CreateInput) { in.UnitNumber = "  " },
		"long unit":      func(in *CreateInput) { in.UnitNumber = strings.Repeat("u", 31) },
		"blank plate":    func(in *CreateInput) { in.PlateNumber = "  " },
		"long plate":     func(in *CreateInput) { in.PlateNumber = strings.Repeat("p", 31) },
		"NUL":            func(in *CreateInput) { in.UnitNumber = "UNIT\x00ONE" },
		"invalid status": func(in *CreateInput) { bad := "maintenance"; in.OperationalStatus = &bad },
	} {
		bad := CreateInput{UnitNumber: "001", PlateNumber: "PLATE-1"}
		change(&bad)
		require.False(t, bad.normalize(), name)
	}
	unicode := CreateInput{UnitNumber: strings.Repeat("é", 30), PlateNumber: "PLATE-3"}
	require.True(t, unicode.normalize())
}

func TestUpdateInputNormalize(t *testing.T) {
	unit, status := " 0004 ", "out_of_service"
	in := UpdateInput{UnitNumber: &unit, OperationalStatus: &status}
	require.True(t, in.normalize())
	require.Equal(t, "0004", *in.UnitNumber)
	require.Equal(t, "out_of_service", *in.OperationalStatus)

	for name, input := range map[string]UpdateInput{
		"empty":          {},
		"blank unit":     {UnitNumber: ptr(" ")},
		"long plate":     {PlateNumber: ptr(strings.Repeat("p", 31))},
		"invalid status": {OperationalStatus: ptr("maintenance")},
	} {
		require.False(t, input.normalize(), name)
	}
}

func TestLocationInputNormalize(t *testing.T) {
	for _, tc := range []struct {
		latitude  float64
		longitude float64
	}{
		{0, 0},
		{-90, -180},
		{90, 180},
	} {
		in := LocationInput{Latitude: ptr(tc.latitude), Longitude: ptr(tc.longitude)}
		require.True(t, in.normalize())
	}
	for name, in := range map[string]LocationInput{
		"missing latitude":      {Longitude: ptr(0.0)},
		"missing longitude":     {Latitude: ptr(0.0)},
		"latitude below range":  {Latitude: ptr(-90.1), Longitude: ptr(0.0)},
		"latitude above range":  {Latitude: ptr(90.1), Longitude: ptr(0.0)},
		"longitude below range": {Latitude: ptr(0.0), Longitude: ptr(-180.1)},
		"longitude above range": {Latitude: ptr(0.0), Longitude: ptr(180.1)},
		"NaN":                   {Latitude: ptr(math.NaN()), Longitude: ptr(0.0)},
		"infinite":              {Latitude: ptr(0.0), Longitude: ptr(math.Inf(1))},
	} {
		require.False(t, in.normalize(), name)
	}
}

func TestReadInputsRejectNullUnknownAndWrongTypes(t *testing.T) {
	for _, body := range []string{
		`{"unit_number":null,"plate_number":"P"}`,
		`{"unit_number":"1","plate_number":"P","extra":true}`,
		`{"unit_number":4,"plate_number":"P"}`,
	} {
		var in CreateInput
		require.Error(t, readBody(body, &in), body)
	}
	for _, body := range []string{`{"plate_number":null}`, `{"role":"admin"}`, `{"unit_number":false}`} {
		var in UpdateInput
		require.Error(t, readBody(body, &in), body)
	}
	var location LocationInput
	require.NoError(t, readBody(`{"latitude":null,"longitude":0}`, &location))
	require.False(t, location.normalize())
	require.Error(t, readBody(`{"latitude":0,"longitude":0,"extra":true}`, &location))
}

func TestHandlerAccessAndFilters(t *testing.T) {
	h := Handler{}
	for _, tc := range []struct {
		method string
		path   string
		role   string
		want   int
	}{
		{http.MethodGet, "/api/ambulances", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/ambulances", "paramedic", http.StatusForbidden},
		{http.MethodPost, "/api/ambulances", "officer", http.StatusForbidden},
		{http.MethodPatch, "/api/ambulances/1", "officer", http.StatusForbidden},
		{http.MethodPut, "/api/ambulances/1/location", "", http.StatusUnauthorized},
		{http.MethodPut, "/api/ambulances/1/location", "officer", http.StatusForbidden},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.role != "" {
			r = r.WithContext(auth.WithUser(r.Context(), auth.User{ID: 1, Role: tc.role}))
		}
		w := httptest.NewRecorder()
		switch tc.method {
		case http.MethodGet:
			h.List(w, r)
		case http.MethodPost:
			h.Create(w, r)
		case http.MethodPatch:
			h.Update(w, r)
		case http.MethodPut:
			h.UpdateLocation(w, r)
		}
		require.Equal(t, tc.want, w.Code)
	}

	for _, path := range []string{
		"/api/ambulances?operational_status=unknown", "/api/ambulances?extra=1",
		"/api/ambulances?operational_status=operational&operational_status=out_of_service",
	} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r = r.WithContext(auth.WithUser(r.Context(), auth.User{ID: 1, Role: "admin"}))
		w := httptest.NewRecorder()
		h.List(w, r)
		require.Equal(t, http.StatusBadRequest, w.Code, path)
	}
}

func TestPathID(t *testing.T) {
	for _, value := range []string{"0", "not-an-id"} {
		r := httptest.NewRequest(http.MethodPatch, "/api/ambulances/"+value, nil)
		r.SetPathValue("id", value)
		_, err := pathID(r)
		require.ErrorIs(t, err, errInvalidInput, value)
	}
}

func readBody(body string, dst any) error {
	r := httptest.NewRequest(http.MethodPost, "/api/ambulances", strings.NewReader(body))
	return httpx.ReadJSON(httptest.NewRecorder(), r, dst)
}

func ptr[T any](value T) *T { return &value }

// TODO 3.6 Sanad
// Test each reason separately including busy by vehicle and by profile
// Old locations and ended assignments shouldn't block dispatch
// Compare all four reads with an empty fleet and one spanning multiple pages
// Check ByID sees uncommitted changes through the same tx
