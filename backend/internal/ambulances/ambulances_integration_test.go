//go:build integration

package ambulances

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestEligibilityReasonsAndAvailableCount(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := availabilityUser(t, db, "admin", "admin", true)

	oldLocation := availabilityVehicle(t, db, "old", "operational", "old")
	availabilityResponder(t, db, "old", true, "on_duty", oldLocation)

	outOfService := availabilityVehicle(t, db, "out", "out_of_service", "current")
	availabilityResponder(t, db, "out", true, "on_duty", outOfService)

	unallocated := availabilityVehicle(t, db, "unallocated", "operational", "current")

	inactive := availabilityVehicle(t, db, "inactive", "operational", "current")
	availabilityResponder(t, db, "inactive", false, "on_duty", inactive)

	nonParamedic := availabilityVehicle(t, db, "officer", "operational", "current")
	availabilityResponderWithRole(t, db, "officer", "officer", true, "on_duty", nonParamedic)

	offDuty := availabilityVehicle(t, db, "off_duty", "operational", "current")
	availabilityResponder(t, db, "off_duty", true, "off_duty", offDuty)

	missingLocation := availabilityVehicle(t, db, "missing", "operational", "missing")
	availabilityResponder(t, db, "missing", true, "on_duty", missingLocation)

	invalidTimestamp := availabilityVehicle(t, db, "invalid_time", "operational", "infinite")
	availabilityResponder(t, db, "invalid_time", true, "on_duty", invalidTimestamp)

	busyVehicle := availabilityVehicle(t, db, "busy_vehicle", "operational", "current")
	busyVehicleResponder := availabilityResponder(t, db, "busy_vehicle", true, "on_duty", busyVehicle)
	insertAvailabilityAssignment(t, db, adminID, busyVehicle, busyVehicleResponder, "active")

	busyResponder := availabilityVehicle(t, db, "busy_responder", "operational", "current")
	busyResponderID := availabilityResponder(t, db, "busy_responder", true, "on_duty", busyResponder)
	otherVehicle := availabilityVehicle(t, db, "other", "operational", "missing")
	insertAvailabilityAssignment(t, db, adminID, otherVehicle, busyResponderID, "active")

	completed := availabilityVehicle(t, db, "completed", "operational", "current")
	completedResponder := availabilityResponder(t, db, "completed", true, "on_duty", completed)
	insertAvailabilityAssignment(t, db, adminID, completed, completedResponder, "completed")

	cancelled := availabilityVehicle(t, db, "cancelled", "operational", "current")
	cancelledResponder := availabilityResponder(t, db, "cancelled", true, "on_duty", cancelled)
	insertAvailabilityAssignment(t, db, adminID, cancelled, cancelledResponder, "cancelled")

	for _, test := range []struct {
		id     int64
		reason string
	}{
		{outOfService, "out_of_service"},
		{unallocated, "unallocated"},
		{inactive, "inactive"},
		{nonParamedic, "inactive"},
		{offDuty, "off_duty"},
		{missingLocation, "missing_location"},
		{invalidTimestamp, "missing_location"},
		{busyVehicle, "busy"},
		{busyResponder, "busy"},
	} {
		t.Run(test.reason+"/"+fmt.Sprint(test.id), func(t *testing.T) {
			var state struct {
				Reason    sql.NullString `db:"reason"`
				Available bool           `db:"available"`
			}
			err := db.GetContext(ctx, &state, availabilityCTE+
				" SELECT reason, (reason IS NULL) AS available FROM vehicles WHERE id = $1", test.id)
			require.NoError(t, err)
			require.False(t, state.Available)
			require.True(t, state.Reason.Valid)
			require.Equal(t, test.reason, state.Reason.String)
		})
	}

	eligible, err := Eligible(ctx, db)
	require.NoError(t, err)
	require.Equal(t, []int64{oldLocation, completed, cancelled}, ambulanceIDs(eligible))
	for _, vehicle := range eligible {
		require.True(t, vehicle.Available)
		require.Nil(t, vehicle.Reason)
		require.NotNil(t, vehicle.LocationUpdatedAt)
		require.Equal(t, time.UTC, vehicle.LocationUpdatedAt.Location())
	}
	count, err := CountAvailable(ctx, db)
	require.NoError(t, err)
	require.Equal(t, len(eligible), count)
}

func TestEligibilityEmptyFleet(t *testing.T) {
	db := testutil.NewDB(t)
	vehicles, err := Eligible(t.Context(), db)
	require.NoError(t, err)
	require.Empty(t, vehicles)
	require.NotNil(t, vehicles)

	count, err := CountAvailable(t.Context(), db)
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestReadsAgreeAcrossPages(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	vehicles, total, err := listAmbulances(ctx, db, "", 1, 20)
	require.NoError(t, err)
	require.Empty(t, vehicles)
	require.Zero(t, total)

	// Every third vehicle is off duty and the rest are available.
	for i := range 25 {
		name := fmt.Sprintf("page_%d", i)
		duty := "on_duty"
		if i%3 == 0 {
			duty = "off_duty"
		}
		availabilityResponder(t, db, name, true, duty, availabilityVehicle(t, db, name, "operational", "current"))
	}

	var available []Ambulance
	for page, want := range map[int]int{1: 20, 2: 5, 3: 0} {
		vehicles, total, err := listAmbulances(ctx, db, "", page, 20)
		require.NoError(t, err)
		require.Equal(t, 25, total)
		require.Len(t, vehicles, want)
	}
	for page := 1; page <= 2; page++ {
		vehicles, _, err := listAmbulances(ctx, db, "", page, 20)
		require.NoError(t, err)
		for _, vehicle := range vehicles {
			one, err := ByID(ctx, db, vehicle.ID)
			require.NoError(t, err)
			require.Equal(t, vehicle, one)
			if vehicle.Available {
				available = append(available, vehicle)
			}
		}
	}
	eligible, err := Eligible(ctx, db)
	require.NoError(t, err)
	require.Len(t, eligible, 16)
	require.Equal(t, available, eligible)
	count, err := CountAvailable(ctx, db)
	require.NoError(t, err)
	require.Equal(t, 16, count)
}

func TestByIDSeesUncommittedChanges(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	id := availabilityVehicle(t, db, "tx", "operational", "current")
	availabilityResponder(t, db, "tx", true, "on_duty", id)

	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "UPDATE ambulances SET operational_status = 'out_of_service' WHERE id = $1", id)
	require.NoError(t, err)

	inside, err := ByID(ctx, tx, id)
	require.NoError(t, err)
	require.False(t, inside.Available)
	require.Equal(t, "out_of_service", *inside.Reason)
	outside, err := ByID(ctx, db, id)
	require.NoError(t, err)
	require.True(t, outside.Available)
}

func TestUpdateLocation(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := availabilityUser(t, db, "admin", "admin", true)
	ownerID := availabilityUser(t, db, "owner", "paramedic", true)
	otherID := availabilityUser(t, db, "other", "paramedic", true)
	ambulanceID := availabilityVehicle(t, db, "location", "operational", "missing")
	var ownerProfileID, otherProfileID int64
	err := db.GetContext(ctx, &ownerProfileID, `INSERT INTO responder_profiles (user_id, ambulance_id, duty_status)
		VALUES ($1, $2, 'on_duty') RETURNING id`, ownerID, ambulanceID)
	require.NoError(t, err)
	err = db.GetContext(ctx, &otherProfileID, `INSERT INTO responder_profiles (user_id, duty_status)
		VALUES ($1, 'on_duty') RETURNING id`, otherID)
	require.NoError(t, err)

	admin, err := updateLocation(ctx, db, auth.User{ID: adminID, Role: "admin"}, ambulanceID,
		LocationInput{Latitude: ptr(0.0), Longitude: ptr(0.0)})
	require.NoError(t, err)
	require.NotNil(t, admin.LocationUpdatedAt)
	require.Equal(t, time.UTC, admin.LocationUpdatedAt.Location())
	require.Equal(t, 0.0, *admin.Latitude)
	require.Equal(t, 0.0, *admin.Longitude)

	insertAvailabilityAssignment(t, db, adminID, ambulanceID, ownerProfileID, "active")
	owner, err := updateLocation(ctx, db, auth.User{ID: ownerID, Role: "paramedic"}, ambulanceID,
		LocationInput{Latitude: ptr(90.0), Longitude: ptr(180.0)})
	require.NoError(t, err)
	require.Equal(t, 90.0, *owner.Latitude)
	require.Equal(t, 180.0, *owner.Longitude)
	require.False(t, owner.Available)
	require.Equal(t, "busy", *owner.Reason)

	before := owner
	_, err = updateLocation(ctx, db, auth.User{ID: otherID, Role: "paramedic"}, ambulanceID,
		LocationInput{Latitude: ptr(10.0), Longitude: ptr(20.0)})
	require.ErrorIs(t, err, errNotOwner)
	_, err = updateLocation(ctx, db, auth.User{ID: adminID, Role: "admin"}, ambulanceID,
		LocationInput{Latitude: ptr(91.0), Longitude: ptr(20.0)})
	require.ErrorIs(t, err, errInvalidInput)
	unchanged, err := ByID(ctx, db, ambulanceID)
	require.NoError(t, err)
	require.Equal(t, *before.Latitude, *unchanged.Latitude)
	require.Equal(t, *before.Longitude, *unchanged.Longitude)
	require.Equal(t, *before.LocationUpdatedAt, *unchanged.LocationUpdatedAt)

	_, err = updateLocation(ctx, db, auth.User{ID: ownerID, Role: "paramedic"}, ambulanceID,
		LocationInput{Latitude: ptr(-10.0), Longitude: ptr(-20.0)})
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE responder_profiles SET ambulance_id = NULL WHERE id = $1", ownerProfileID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE responder_profiles SET ambulance_id = $2 WHERE id = $1", otherProfileID, ambulanceID)
	require.NoError(t, err)
	_, err = updateLocation(ctx, db, auth.User{ID: ownerID, Role: "paramedic"}, ambulanceID,
		LocationInput{Latitude: ptr(1.0), Longitude: ptr(2.0)})
	require.ErrorIs(t, err, errNotOwner)
	newOwner, err := updateLocation(ctx, db, auth.User{ID: otherID, Role: "paramedic"}, ambulanceID,
		LocationInput{Latitude: ptr(-90.0), Longitude: ptr(-180.0)})
	require.NoError(t, err)
	require.Equal(t, -90.0, *newOwner.Latitude)
	require.Equal(t, -180.0, *newOwner.Longitude)

	var auditCount int
	require.NoError(t, db.GetContext(ctx, &auditCount, `SELECT count(*) FROM audit_logs
		WHERE action = 'ambulance.location' AND entity_type = 'ambulance' AND entity_id = $1`, ambulanceID))
	require.Equal(t, 4, auditCount)
	var lastActorID int64
	require.NoError(t, db.GetContext(ctx, &lastActorID, `SELECT user_id FROM audit_logs
		WHERE action = 'ambulance.location' AND entity_id = $1 ORDER BY id DESC LIMIT 1`, ambulanceID))
	require.Equal(t, otherID, lastActorID)

	_, err = updateLocation(ctx, db, auth.User{ID: adminID, Role: "admin"}, ambulanceID+1000,
		LocationInput{Latitude: ptr(0.0), Longitude: ptr(0.0)})
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func ambulanceIDs(vehicles []Ambulance) []int64 {
	ids := make([]int64, len(vehicles))
	for i, vehicle := range vehicles {
		ids[i] = vehicle.ID
	}
	return ids
}

func availabilityUser(t *testing.T, db *sqlx.DB, name, role string, active bool) int64 {
	t.Helper()
	var id int64
	err := db.GetContext(t.Context(), &id, `INSERT INTO users
		(name, email, phone, password_hash, role, is_active)
		VALUES ($1, $2, '000', 'unused', $3, $4) RETURNING id`,
		"User "+name, name+"@example.test", role, active)
	require.NoError(t, err)
	return id
}

func availabilityVehicle(t *testing.T, db *sqlx.DB, name, status, location string) int64 {
	t.Helper()
	var id int64
	var err error
	switch location {
	case "current":
		err = db.GetContext(t.Context(), &id, `INSERT INTO ambulances
			(unit_number, plate_number, operational_status, latitude, longitude, location_updated_at)
			VALUES ($1, $2, $3, 32.9, 13.2, statement_timestamp()) RETURNING id`,
			"UNIT-"+name, "PLATE-"+name, status)
	case "old":
		err = db.GetContext(t.Context(), &id, `INSERT INTO ambulances
			(unit_number, plate_number, operational_status, latitude, longitude, location_updated_at)
			VALUES ($1, $2, $3, 32.9, 13.2, statement_timestamp() - interval '10 years') RETURNING id`,
			"UNIT-"+name, "PLATE-"+name, status)
	case "infinite":
		err = db.GetContext(t.Context(), &id, `INSERT INTO ambulances
			(unit_number, plate_number, operational_status, latitude, longitude, location_updated_at)
			VALUES ($1, $2, $3, 32.9, 13.2, 'infinity') RETURNING id`,
			"UNIT-"+name, "PLATE-"+name, status)
	case "missing":
		err = db.GetContext(t.Context(), &id, `INSERT INTO ambulances (unit_number, plate_number, operational_status)
			VALUES ($1, $2, $3) RETURNING id`, "UNIT-"+name, "PLATE-"+name, status)
	default:
		t.Fatalf("unknown location fixture %q", location)
	}
	require.NoError(t, err)
	return id
}

func availabilityResponder(t *testing.T, db *sqlx.DB, name string, active bool, duty string, ambulanceID int64) int64 {
	return availabilityResponderWithRole(t, db, name, "paramedic", active, duty, ambulanceID)
}

func availabilityResponderWithRole(t *testing.T, db *sqlx.DB, name, role string, active bool, duty string, ambulanceID int64) int64 {
	t.Helper()
	userID := availabilityUser(t, db, name, role, active)
	var responderID int64
	err := db.GetContext(t.Context(), &responderID, `INSERT INTO responder_profiles (user_id, ambulance_id, duty_status)
		VALUES ($1, $2, $3) RETURNING id`, userID, ambulanceID, duty)
	require.NoError(t, err)
	return responderID
}

func insertAvailabilityAssignment(t *testing.T, db *sqlx.DB, adminID, ambulanceID, responderID int64, status string) {
	t.Helper()
	var reportID int64
	err := db.GetContext(t.Context(), &reportID, `INSERT INTO emergency_reports
		(reference, contact_phone, category, description) VALUES (gen_random_uuid(), '000', 'injury', 'Synthetic test') RETURNING id`)
	require.NoError(t, err)
	if status == "active" {
		_, err = db.ExecContext(t.Context(), `INSERT INTO dispatch_assignments
			(report_id, ambulance_id, responder_id, assigned_by, status)
			VALUES ($1, $2, $3, $4, 'active')`, reportID, ambulanceID, responderID, adminID)
	} else {
		_, err = db.ExecContext(t.Context(), `INSERT INTO dispatch_assignments
			(report_id, ambulance_id, responder_id, assigned_by, status, ended_at)
			VALUES ($1, $2, $3, $4, $5, statement_timestamp())`, reportID, ambulanceID, responderID, adminID, status)
	}
	require.NoError(t, err)
}
