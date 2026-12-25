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
		normalizeLocationTime(&vehicles[i])
	}
	return vehicles, err
}

func CountAvailable(ctx context.Context, q sqlx.ExtContext) (int, error) {
	var count int
	err := sqlx.GetContext(ctx, q, &count, availabilityCTE+
		" SELECT count(*) FROM vehicles WHERE reason IS NULL")
	return count, err
}

func listAmbulances(ctx context.Context, q sqlx.ExtContext, status string, page, limit int) ([]Ambulance, int, error) {
	const from = ` FROM vehicles WHERE ($1::text = '' OR operational_status = $1)`
	var total int
	if err := sqlx.GetContext(ctx, q, &total, availabilityCTE+" SELECT count(*)"+from, status); err != nil {
		return nil, 0, err
	}
	vehicles := []Ambulance{}
	err := sqlx.SelectContext(ctx, q, &vehicles, availabilityCTE+" SELECT "+availabilityColumns+from+
		" ORDER BY id LIMIT $2 OFFSET $3", status, limit, (page-1)*limit)
	for i := range vehicles {
		normalizeLocationTime(&vehicles[i])
	}
	return vehicles, total, err
}

func ByID(ctx context.Context, q sqlx.ExtContext, id int64) (Ambulance, error) {
	var vehicle Ambulance
	err := sqlx.GetContext(ctx, q, &vehicle, availabilityCTE+" SELECT "+availabilityColumns+
		" FROM vehicles WHERE id = $1", id)
	if err == nil {
		normalizeLocationTime(&vehicle)
	}
	return vehicle, err
}

func normalizeLocationTime(vehicle *Ambulance) {
	if vehicle.LocationUpdatedAt != nil {
		*vehicle.LocationUpdatedAt = vehicle.LocationUpdatedAt.UTC()
	}
}

func saveLocation(ctx context.Context, tx *sqlx.Tx, id int64, latitude, longitude float64) error {
	_, err := tx.ExecContext(ctx, `UPDATE ambulances
		SET latitude = $2, longitude = $3, location_updated_at = statement_timestamp()
		WHERE id = $1`, id, latitude, longitude)
	return err
}

// The availability query keeps the dashboard and dispatch count on the same rules.
