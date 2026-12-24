package routing

import (
	"errors"
	"math"
)

const earthRadiusMeters = 6371000

var errInvalidPoint = errors.New("invalid coordinates")

// HaversineMeters returns the unrounded straight-line distance and works offline.
func HaversineMeters(a, b Point) (float64, error) {
	if !a.valid() || !b.valid() {
		return 0, errInvalidPoint
	}
	radians := func(degrees float64) float64 { return degrees * math.Pi / 180 }
	lat := math.Sin(radians(b.Latitude-a.Latitude) / 2)
	lon := math.Sin(radians(b.Longitude-a.Longitude) / 2)
	h := lat*lat + math.Cos(radians(a.Latitude))*math.Cos(radians(b.Latitude))*lon*lon
	// Rounding can push h just above 1 near opposite points.
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(min(h, 1))), nil
}
