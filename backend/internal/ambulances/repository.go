package ambulances

import (
	"context"

	"github.com/jmoiron/sqlx"
)

const availabilityCTE = `WITH vehicles AS (
	SELECT m.id, m.unit_number, m.plate_number, m.operational_status,
		m.latitude, m.longitude,
		CASE WHEN isfinite(m.location_updated_at) THEN m.location_updated_at END AS location_updated_at,
		p.id AS responder_id, u.name AS responder_name,
		CASE
			WHEN m.operational_status <> 'operational' THEN 'out_of_service'
			WHEN p.id IS NULL THEN 'unallocated'
			WHEN u.id IS NULL OR NOT u.is_active OR u.role <> 'paramedic' THEN 'inactive'
			WHEN p.duty_status <> 'on_duty' THEN 'off_duty'
			WHEN m.latitude IS NULL OR m.longitude IS NULL OR m.location_updated_at IS NULL
				OR NOT isfinite(m.location_updated_at)
				OR m.latitude NOT BETWEEN -90 AND 90 OR m.longitude NOT BETWEEN -180 AND 180
				THEN 'missing_location'
			WHEN EXISTS (
				SELECT 1 FROM dispatch_assignments a
				WHERE a.status = 'active' AND (a.ambulance_id = m.id OR a.responder_id = p.id)
			) THEN 'busy'
			ELSE NULL
		END AS reason
	FROM ambulances m
	LEFT JOIN responder_profiles p ON p.ambulance_id = m.id
	LEFT JOIN users u ON u.id = p.user_id
)`

const availabilityColumns = `id, unit_number, plate_number, operational_status, latitude, longitude,
	location_updated_at, responder_id, responder_name, reason, (reason IS NULL) AS available`

func Eligible(ctx context.Context, q sqlx.ExtContext) ([]Ambulance, error) {
	vehicles := []Ambulance{}
	err := sqlx.SelectContext(ctx, q, &vehicles, availabilityCTE+
		" SELECT "+availabilityColumns+" FROM vehicles WHERE reason IS NULL ORDER BY id")
	for i := range vehicles {
		if vehicles[i].LocationUpdatedAt != nil {
			*vehicles[i].LocationUpdatedAt = vehicles[i].LocationUpdatedAt.UTC()
		}
	}
	return vehicles, err
}

func CountAvailable(ctx context.Context, q sqlx.ExtContext) (int, error) {
	var count int
	err := sqlx.GetContext(ctx, q, &count, availabilityCTE+
		" SELECT count(*) FROM vehicles WHERE reason IS NULL")
	return count, err
}

// TODO 3.3 Sanad
//   func listAmbulances(ctx context.Context, q sqlx.ExtContext, status string, page, limit int) ([]Ambulance, int, error)
//   func ByID(ctx context.Context, q sqlx.ExtContext, id int64) (Ambulance, error)
//
// Use explicit columns and parameters
// Keep unallocated vehicles when joining responder_profiles and users
// Order by ID and count filtered matches before pagination
// Empty status means all vehicles
// Use availabilityCTE for available and reason in both reads
// After a write return ByID from the same tx
// Preserve sql.ErrNoRows and unique violations

// TODO 3.5 Sanad
// Save both coordinates and location_updated_at together using database time
// Keep only the latest location

// The availability query keeps the dashboard and dispatch count on the same rules.
