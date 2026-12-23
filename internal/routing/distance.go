package routing

// TODO 5.1 Amjad
// Use Haversine to get the distance from each ambulance to the incident
//
//   func HaversineMeters(a, b Point) (float64, error)
//
// Check both points as described in model.go and return an error if either is invalid
// Use the math package with an Earth radius of 6371000 meters
// Return the distance in meters without rounding
// Identical points should give zero
// Watch for rounding errors with points on opposite sides of the Earth
//
// Keep this offline so I can use it to rank ambulances if OSRM fails
