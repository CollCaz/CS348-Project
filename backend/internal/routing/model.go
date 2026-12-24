package routing

type Point struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// valid also rejects NaN because every comparison with it is false.
func (p Point) valid() bool {
	return p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180
}

// Route holds [longitude, latitude] pairs. Missing estimates stay nil.
type Route struct {
	Coordinates     [][2]float64 `json:"coordinates"`
	DistanceMeters  *float64     `json:"distance_meters"`
	DurationSeconds *float64     `json:"duration_seconds"`
}
