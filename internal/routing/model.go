package routing

// TODO 5.1 Amjad
// Point uses finite float64 degrees including zero
// Latitude ranges from -90 to 90 and Longitude from -180 to 180
//
// Route needs Coordinates [][2]float64 in GeoJSON order [longitude, latitude]
// Use *float64 for DistanceMeters and DurationSeconds with nil for missing estimates
//
// I'll handle the interface, database, handlers, DTOs, ranking and permissions
// Officers and admins can view candidates and routes
// Paramedics can only view routes for their own active assignments
