package routing

// TODO 5.1 Amjad
// Put your routing tests here and I'll cover dispatch separately
// Use testing and testify/require with synthetic coordinates
// Use httptest.NewServer so the tests run without OSRM or PostgreSQL
//
// HaversineMeters
// Check identical points and points on opposite sides of the Earth
// Swapping the points should give the same distance
// One degree along the equator should be about 111195 meters
// Cover zero and both limits as well as values outside the range, NaN and infinity
//
// Durations
// Check for one driving request with longitude first and the incident last
// Verify the source indices and use different times including zero to check ordering
// Missing, extra, null or negative entries should fail the whole batch
//
// Route
// Check direction and coordinate order along with the GeoJSON options
// Verify meters and seconds and check that missing estimates stay nil
// Cover NoRoute and an empty routes array
// Reject malformed geometry, invalid coordinates and invalid estimates
//
// For both calls test HTTP errors and OSRM codes other than "Ok"
// Cover malformed or oversized JSON as well as cancellation and timeout
// Have the slow handler wait for its request context to end instead of sleeping
// Check that errors never include URLs, coordinates or response bodies
// Disabled routing, invalid points and empty origins should make no requests
//
// Set up .env as described in README.md and run this from the repo root
// docker compose run --rm --build tools go test ./internal/routing
