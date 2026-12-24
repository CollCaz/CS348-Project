package routing

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var invalidPoints = []Point{
	{Latitude: 90.001}, {Latitude: -90.001}, {Longitude: 180.001}, {Longitude: -180.001},
	{Latitude: math.NaN()}, {Longitude: math.NaN()},
	{Latitude: math.Inf(1)}, {Longitude: math.Inf(-1)},
}

func TestHaversineMeters(t *testing.T) {
	for _, tc := range []struct {
		name  string
		a, b  Point
		want  float64
		delta float64
	}{
		{"identical", Point{12.5, 40.25}, Point{12.5, 40.25}, 0, 0},
		{"zero", Point{}, Point{}, 0, 0},
		{"one degree on the equator", Point{}, Point{Longitude: 1}, 111195, 1},
		{"poles", Point{Latitude: 90}, Point{Latitude: -90}, math.Pi * 6371000, 1e-3},
		{"opposite on the equator", Point{Longitude: -90}, Point{Longitude: 90}, math.Pi * 6371000, 1e-3},
		{"near opposite", Point{45.1, 10.1}, Point{-45.1, -169.9}, math.Pi * 6371000, 1},
		// Without the guard, rounding makes this one NaN.
		{"rounds past opposite", Point{48.9132348163594, 108.76698766943646}, Point{-48.9132348163594, -71.23301233056354}, math.Pi * 6371000, 1e-3},
		{"across the date line", Point{Longitude: 179.5}, Point{Longitude: -179.5}, 111195, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := HaversineMeters(tc.a, tc.b)
			require.NoError(t, err)
			require.InDelta(t, tc.want, got, tc.delta)
			back, err := HaversineMeters(tc.b, tc.a)
			require.NoError(t, err)
			require.InDelta(t, got, back, 1e-6)
		})
	}
	for _, p := range invalidPoints {
		_, err := HaversineMeters(p, Point{})
		require.Error(t, err)
		_, err = HaversineMeters(Point{}, p)
		require.Error(t, err)
	}
}

// serve answers every request with the given body and records the requests.
func serve(t *testing.T, status int, body string) (*OSRM, *[]*http.Request) {
	t.Helper()
	requests := &[]*http.Request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests = append(*requests, r)
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return NewOSRM(server.URL, 5*time.Second), requests
}

func TestDurations(t *testing.T) {
	client, requests := serve(t, http.StatusOK, `{"code":"Ok","durations":[[30.5],[0],[12]]}`)
	got, err := client.Durations(t.Context(), []Point{{1.5, 20}, {0, 0}, {-3, -40.25}}, Point{5, 60})
	require.NoError(t, err)
	require.Equal(t, []float64{30.5, 0, 12}, got)
	require.Len(t, *requests, 1)
	r := (*requests)[0]
	require.Equal(t, http.MethodGet, r.Method)
	require.Equal(t, "/table/v1/driving/20,1.5;0,0;-40.25,-3;60,5", r.URL.Path)
	query := strings.ReplaceAll(r.URL.RawQuery, "%3B", ";")
	require.ElementsMatch(t, []string{"sources=0;1;2", "destinations=3", "annotations=duration"}, strings.Split(query, "&"))
}

func TestDurationsRejectsBadResponses(t *testing.T) {
	for _, body := range []string{
		`{"code":"Ok"}`,
		`{"code":"Ok","durations":[[1]]}`,
		`{"code":"Ok","durations":[[1],[2],[3]]}`,
		`{"code":"Ok","durations":[[1],[]]}`,
		`{"code":"Ok","durations":[[1],null]}`,
		`{"code":"Ok","durations":[[1],[2,3]]}`,
		`{"code":"Ok","durations":[[1],[null]]}`,
		`{"code":"Ok","durations":[[1],[-1]]}`,
		`{"code":"Ok","durations":[[1],[1e999]]}`,
		`{"code":"Ok","durations":[[1],["2"]]}`,
		`{"code":"NoTable","durations":[[1],[2]]}`,
		`{"durations":[[1],[2]]}`,
	} {
		client, _ := serve(t, http.StatusOK, body)
		got, err := client.Durations(t.Context(), []Point{{}, {}}, Point{})
		require.Error(t, err, body)
		require.Nil(t, got, body)
	}
}

func TestRoute(t *testing.T) {
	client, requests := serve(t, http.StatusOK, `{"code":"Ok","routes":[
		{"distance":1500.5,"duration":0,"geometry":{"type":"LineString","coordinates":[[20,1.5],[0,0],[60,5]]}},
		{"distance":1,"duration":1,"geometry":{"type":"LineString","coordinates":[[1,1],[2,2]]}}]}`)
	got, err := client.Route(t.Context(), Point{1.5, 20}, Point{5, 60})
	require.NoError(t, err)
	distance, duration := 1500.5, 0.0
	require.Equal(t, Route{
		Coordinates:    [][2]float64{{20, 1.5}, {0, 0}, {60, 5}},
		DistanceMeters: &distance, DurationSeconds: &duration,
	}, got)
	require.Len(t, *requests, 1)
	r := (*requests)[0]
	require.Equal(t, "/route/v1/driving/20,1.5;60,5", r.URL.Path)
	require.Equal(t, "geojson", r.URL.Query().Get("geometries"))
	require.Equal(t, "full", r.URL.Query().Get("overview"))
}

func TestRouteKeepsMissingEstimatesNil(t *testing.T) {
	const geometry = `"geometry":{"type":"LineString","coordinates":[[0,0],[1,1]]}`
	for _, route := range []string{`{` + geometry + `}`, `{"distance":null,"duration":null,` + geometry + `}`} {
		client, _ := serve(t, http.StatusOK, `{"code":"Ok","routes":[`+route+`]}`)
		got, err := client.Route(t.Context(), Point{}, Point{1, 1})
		require.NoError(t, err)
		require.Nil(t, got.DistanceMeters)
		require.Nil(t, got.DurationSeconds)
	}
}

func TestRouteRejectsBadResponses(t *testing.T) {
	line := func(coordinates string) string {
		return `{"code":"Ok","routes":[{"geometry":{"type":"LineString","coordinates":` + coordinates + `}}]}`
	}
	estimate := func(field string) string {
		return `{"code":"Ok","routes":[{` + field + `,"geometry":{"type":"LineString","coordinates":[[0,0],[1,1]]}}]}`
	}
	for _, body := range []string{
		`{"code":"NoRoute","routes":[]}`,
		`{"code":"Ok","routes":[]}`,
		`{"code":"Ok"}`,
		`{"code":"Ok","routes":[{}]}`,
		`{"code":"Ok","routes":[{"geometry":{"type":"Point","coordinates":[[0,0],[1,1]]}}]}`,
		`{"code":"Ok","routes":[{"geometry":"encoded"}]}`,
		line(`[]`), line(`[[0,0]]`), line(`[[0,0],[1]]`), line(`[[0,0],[1,2,3]]`),
		line(`[[0,0],null]`), line(`[[0,0],[1,null]]`), line(`[[0,0],[181,0]]`), line(`[[0,0],[0,91]]`),
		estimate(`"distance":-1`), estimate(`"duration":-1`),
		estimate(`"distance":1e999`), estimate(`"duration":"5"`),
	} {
		client, _ := serve(t, http.StatusOK, body)
		got, err := client.Route(t.Context(), Point{}, Point{1, 1})
		require.Error(t, err, body)
		require.Equal(t, Route{}, got, body)
	}
}

func requireBothFail(t *testing.T, ctx context.Context, client *OSRM) {
	t.Helper()
	durations, err := client.Durations(ctx, []Point{{12.345, 67.891}}, Point{1, 2})
	require.Error(t, err)
	require.Nil(t, durations)
	requireRedacted(t, err)
	route, err := client.Route(ctx, Point{12.345, 67.891}, Point{1, 2})
	require.Error(t, err)
	require.Equal(t, Route{}, route)
	requireRedacted(t, err)
}

func requireRedacted(t *testing.T, err error) {
	t.Helper()
	for _, private := range []string{"12.345", "67.891", "http", "127.0.0.1", "driving", "upstream-secret"} {
		require.NotContains(t, err.Error(), private)
	}
}

func TestOSRMErrors(t *testing.T) {
	// The oversized body is otherwise valid, so only the read limit can reject it.
	padding := strings.Repeat(" ", maxResponseBytes)
	for _, tc := range []struct {
		status int
		body   string
	}{
		{http.StatusInternalServerError, "upstream-secret"},
		{http.StatusBadRequest, `{"code":"InvalidQuery","message":"upstream-secret"}`},
		{http.StatusCreated, `{"code":"Ok","durations":[[1]],"routes":[{"geometry":{"type":"LineString","coordinates":[[0,0],[1,1]]}}]}`},
		{http.StatusOK, "upstream-secret"},
		{http.StatusOK, ""},
		{http.StatusOK, `{"code":"Ok","durations":[[1]]} upstream-secret`},
		{http.StatusOK, `{"code":"Ok","durations":[[1]],"routes":[{"geometry":{"type":"LineString","coordinates":[[0,0],[1,1]]}}]}` + padding},
	} {
		client, _ := serve(t, tc.status, tc.body)
		requireBothFail(t, t.Context(), client)
	}
}

func TestOSRMDoesNotFollowRedirects(t *testing.T) {
	target, requests := serve(t, http.StatusOK, `{"code":"Ok","durations":[[1]]}`)
	server := httptest.NewServer(http.RedirectHandler(target.baseURL, http.StatusFound))
	defer server.Close()
	requireBothFail(t, t.Context(), NewOSRM(server.URL, 5*time.Second))
	require.Empty(t, *requests)
}

func TestOSRMConnectionErrors(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	requireBothFail(t, t.Context(), NewOSRM(server.URL, 5*time.Second))
	requireBothFail(t, t.Context(), NewOSRM("http://bad\nhost", 5*time.Second))
}

func TestOSRMCancellationAndTimeout(t *testing.T) {
	started := make(chan struct{}, 1)
	stopped := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-r.Context().Done()
		stopped <- struct{}{}
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() {
		<-started
		cancel()
	}()
	_, err := NewOSRM(server.URL, time.Minute).Route(ctx, Point{12.345, 67.891}, Point{})
	require.ErrorIs(t, err, context.Canceled)
	requireRedacted(t, err)
	<-stopped

	_, err = NewOSRM(server.URL, 50*time.Millisecond).Durations(t.Context(), []Point{{12.345, 67.891}}, Point{})
	require.Error(t, err)
	requireRedacted(t, err)
	<-started
	<-stopped
}

func TestOSRMSkipsRequests(t *testing.T) {
	requireBothFail(t, t.Context(), NewOSRM("", time.Second))

	client, requests := serve(t, http.StatusOK, `{"code":"Ok","durations":[[1]]}`)
	got, err := client.Durations(t.Context(), nil, Point{})
	require.NoError(t, err)
	require.Equal(t, []float64{}, got)
	for _, p := range invalidPoints {
		_, err := client.Durations(t.Context(), []Point{{}, p}, Point{})
		require.Error(t, err)
		_, err = client.Durations(t.Context(), []Point{{}}, p)
		require.Error(t, err)
		_, err = client.Route(t.Context(), p, Point{})
		require.Error(t, err)
		_, err = client.Route(t.Context(), Point{}, p)
		require.Error(t, err)
	}
	require.Empty(t, *requests)
}
