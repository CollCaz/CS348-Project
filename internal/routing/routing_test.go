package routing

// TODO 5.1 Amjad
// Use synthetic points and httptest.NewServer without PostgreSQL or live OSRM
// I'll cover dispatch
//
// Test Haversine symmetry, identical and opposite points
// One degree along the equator is about 111195 meters
// Cover zero, bounds, invalid ranges, NaN and infinity
//
// Check one Table request with longitude first, incident last and correct indices
// Verify duration order including zero and reject missing, extra, null or negative values
//
// Check Route direction, coordinate order, GeoJSON options, meters, seconds and nil estimates
// Reject NoRoute, empty routes, bad geometry, coordinates or estimates
//
// Test HTTP and OSRM errors, malformed or oversized JSON, cancellation and timeout
// Wait for request cancellation without sleeps and check error redaction
// Disabled routing, invalid points and empty origins should make no requests
//
// docker compose run --rm --build tools go test ./internal/routing
