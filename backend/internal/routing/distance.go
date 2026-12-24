package routing

// TODO 5.1 Amjad
//   func HaversineMeters(a, b Point) (float64, error)
//
// Validate both points and return an error for invalid input
// Use Haversine with a 6371000 meter radius and return unrounded meters
// Return zero for identical points and guard against rounding near opposite points
// I'll use this offline if OSRM fails
