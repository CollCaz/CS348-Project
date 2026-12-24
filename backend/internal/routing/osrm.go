package routing

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxResponseBytes = 4 << 20

// Errors stay generic because net/http errors include the URL and its coordinates.
var (
	errDisabled    = errors.New("routing is disabled")
	errRequest     = errors.New("routing request failed")
	errBadResponse = errors.New("invalid routing response")
)

type OSRM struct {
	baseURL string
	client  *http.Client
}

func NewOSRM(baseURL string, timeout time.Duration) *OSRM {
	return &OSRM{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: timeout,
			// Never forward coordinates to another host.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Durations returns the seconds from each origin to the destination in input order.
func (c *OSRM) Durations(ctx context.Context, origins []Point, destination Point) ([]float64, error) {
	if c.baseURL == "" {
		return nil, errDisabled
	}
	points := append(append([]Point{}, origins...), destination)
	coordinates, err := joinPoints(points)
	if err != nil {
		return nil, err
	}
	if len(origins) == 0 {
		return []float64{}, nil
	}

	sources := make([]string, len(origins))
	for i := range origins {
		sources[i] = strconv.Itoa(i)
	}
	var body struct {
		Code string `json:"code"`
		// Pointers tell null apart from zero.
		Durations [][]*float64 `json:"durations"`
	}
	path := "/table/v1/driving/" + coordinates + "?sources=" + strings.Join(sources, "%3B") +
		"&destinations=" + strconv.Itoa(len(origins)) + "&annotations=duration"
	if err := c.get(ctx, path, &body); err != nil {
		return nil, err
	}
	if body.Code != "Ok" || len(body.Durations) != len(origins) {
		return nil, errBadResponse
	}
	durations := make([]float64, len(origins))
	for i, row := range body.Durations {
		if len(row) != 1 || row[0] == nil || *row[0] < 0 {
			return nil, errBadResponse
		}
		durations[i] = *row[0]
	}
	return durations, nil
}

func (c *OSRM) Route(ctx context.Context, origin, destination Point) (Route, error) {
	if c.baseURL == "" {
		return Route{}, errDisabled
	}
	coordinates, err := joinPoints([]Point{origin, destination})
	if err != nil {
		return Route{}, err
	}

	var body struct {
		Code   string `json:"code"`
		Routes []struct {
			Distance *float64 `json:"distance"`
			Duration *float64 `json:"duration"`
			Geometry struct {
				Type        string       `json:"type"`
				Coordinates [][]*float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"routes"`
	}
	path := "/route/v1/driving/" + coordinates + "?geometries=geojson&overview=full"
	if err := c.get(ctx, path, &body); err != nil {
		return Route{}, err
	}
	if body.Code != "Ok" || len(body.Routes) == 0 {
		return Route{}, errBadResponse
	}
	first := body.Routes[0]
	if first.Geometry.Type != "LineString" || len(first.Geometry.Coordinates) < 2 ||
		(first.Distance != nil && *first.Distance < 0) || (first.Duration != nil && *first.Duration < 0) {
		return Route{}, errBadResponse
	}
	line := make([][2]float64, len(first.Geometry.Coordinates))
	for i, pair := range first.Geometry.Coordinates {
		if len(pair) != 2 || pair[0] == nil || pair[1] == nil {
			return Route{}, errBadResponse
		}
		if !(Point{Latitude: *pair[1], Longitude: *pair[0]}).valid() {
			return Route{}, errBadResponse
		}
		line[i] = [2]float64{*pair[0], *pair[1]}
	}
	return Route{Coordinates: line, DistanceMeters: first.Distance, DurationSeconds: first.Duration}, nil
}

// joinPoints formats longitude,latitude pairs separated by semicolons.
func joinPoints(points []Point) (string, error) {
	pairs := make([]string, len(points))
	for i, p := range points {
		if !p.valid() {
			return "", errInvalidPoint
		}
		pairs[i] = strconv.FormatFloat(p.Longitude, 'f', -1, 64) + "," + strconv.FormatFloat(p.Latitude, 'f', -1, 64)
	}
	return strings.Join(pairs, ";"), nil
}

// get decodes one bounded JSON response. JSON cannot hold NaN and decoding rejects overflow.
func (c *OSRM) get(ctx context.Context, path string, dst any) error {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return errRequest
	}
	resp, err := c.client.Do(r)
	if err != nil {
		return requestError(ctx)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errRequest
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return requestError(ctx)
	}
	if len(body) > maxResponseBytes || json.Unmarshal(body, dst) != nil {
		return errBadResponse
	}
	return nil
}

func requestError(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errRequest
}
