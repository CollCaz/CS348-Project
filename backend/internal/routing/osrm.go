package routing

// TODO 5.1 Amjad
//   func NewOSRM(baseURL string, timeout time.Duration) *OSRM
//   func (c *OSRM) Durations(ctx context.Context, origins []Point, destination Point) ([]float64, error)
//   func (c *OSRM) Route(ctx context.Context, origin, destination Point) (Route, error)
//
// I'll pass OSRM_BASE_URL and a positive OSRM_TIMEOUT defaulting to 3s
// Use net/http and return an error without sending anything if the URL is empty
// Validate points first and send only synthetic longitude,latitude pairs separated by semicolons
// Respect ctx and timeout, bound reads and close bodies
// Require HTTP 200 and valid JSON with OSRM code "Ok"
// Keep URLs, coordinates and bodies out of logs and errors
//
// GET /table/v1/driving/{coordinates}
// Send N origins then the destination in one request
// Use semicolon separated sources 0 through N-1, destinations=N and annotations=duration
// Empty origins return an empty slice without a request
// Require exactly N rows with one finite nonnegative duration in seconds each
// Preserve input order and return nil and an error for any failure including nulls
// I'll fall back to distance for the whole batch
//
// GET /route/v1/driving/{origin};{destination}?geometries=geojson&overview=full
// The first route must have a LineString with at least two valid points
// Leave absent estimates nil and reject negative or nonfinite values
// Return Route{} and an error on failure and I'll mark the route unavailable
