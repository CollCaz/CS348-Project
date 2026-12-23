package routing

// TODO 5.1 Amjad
// Use net/http for the OSRM client with these signatures
//
//   func NewOSRM(baseURL string, timeout time.Duration) *OSRM
//   func (c *OSRM) Durations(ctx context.Context, origins []Point, destination Point) ([]float64, error)
//   func (c *OSRM) Route(ctx context.Context, origin, destination Point) (Route, error)
//
// I'll read OSRM_BASE_URL and OSRM_TIMEOUT and pass them to NewOSRM
// The timeout will be positive and defaults to 3s
// An empty URL means routing is disabled so skip the request and return an error
//
// Durations should get all driving times in one request
// GET /table/v1/driving/{coordinates}
// Put the N ambulances first and the incident last
// Set sources to the indices 0 through N-1 separated by semicolons
// Use destinations=N and annotations=duration
// If there are no ambulances return an empty slice without making a request
//
// I need one time in seconds per ambulance in the same order I sent them
// Expect exactly N rows with one finite nonnegative number per row
// If any value is missing, null or invalid return nil and an error
// I'll then rank all ambulances by straight-line distance
//
// Route should use the first route returned by OSRM
// GET /route/v1/driving/{origin};{destination}?geometries=geojson&overview=full
// Check that the geometry is a LineString with at least two valid coordinate pairs
// Leave missing estimates nil and reject negative or nonfinite values
// On failure return Route{} and an error
// I'll return both points and mark the route unavailable
//
// For both calls check the points before sending anything
// Only send synthetic coordinates as longitude,latitude pairs separated by semicolons
// Respect ctx and the timeout and limit how much you read before closing the body
// Require HTTP 200 and valid JSON with OSRM code "Ok"
// Return an error without partial results if the request fails
// Keep URLs, coordinates and response bodies out of logs and errors
