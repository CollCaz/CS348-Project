package routing

// TODO 5.1 Amjad
// Define Point and Route here so I can use them in dispatch
//
// Point needs Latitude and Longitude as float64 values in degrees
// Both must be finite and zero is valid for either
// Latitude goes from -90 to 90 and longitude from -180 to 180
//
// Route needs Coordinates [][2]float64 in GeoJSON order [longitude, latitude]
// Use *float64 for DistanceMeters and DurationSeconds
// Keep missing estimates nil so we can tell them apart from zero
//
// You only need to work in this package
// I'll handle the interface and database access along with the handlers and DTOs
// I'll also handle ranking and permissions in dispatch
// Officers and admins can list candidates and view routes
// Paramedics can only view routes for their own active assignments
