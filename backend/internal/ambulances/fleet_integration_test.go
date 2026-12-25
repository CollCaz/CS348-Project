//go:build integration

package ambulances

import (
	"database/sql"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestCreateAndListAmbulances(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := availabilityUser(t, db, "fleetadmin", "admin", true)

	first, err := createAmbulance(ctx, db, adminID, CreateInput{UnitNumber: " 001 ", PlateNumber: " PLATE-1 "})
	require.NoError(t, err)
	require.Equal(t, "001", first.UnitNumber)
	require.Equal(t, "PLATE-1", first.PlateNumber)
	require.Equal(t, "operational", first.OperationalStatus)
	require.Nil(t, first.Latitude)
	require.Nil(t, first.ResponderID)
	require.False(t, first.Available)
	require.NotNil(t, first.Reason)
	require.Equal(t, "unallocated", *first.Reason)

	status := "out_of_service"
	second, err := createAmbulance(ctx, db, adminID, CreateInput{
		UnitNumber: "002", PlateNumber: "PLATE-2", OperationalStatus: &status,
	})
	require.NoError(t, err)
	require.Equal(t, "out_of_service", second.OperationalStatus)
	require.NotNil(t, second.Reason)
	require.Equal(t, "out_of_service", *second.Reason)

	items, total, err := listAmbulances(ctx, db, "", 1, 1)
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Len(t, items, 1)
	require.Equal(t, first.ID, items[0].ID)
	items, total, err = listAmbulances(ctx, db, "out_of_service", 1, 20)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, second.ID, items[0].ID)
	items, total, err = listAmbulances(ctx, db, "operational", 2, 20)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Empty(t, items)
	require.NotNil(t, items)

	var event struct {
		ActorID    int64  `db:"user_id"`
		Action     string `db:"action"`
		EntityType string `db:"entity_type"`
		EntityID   int64  `db:"entity_id"`
	}
	require.NoError(t, db.GetContext(ctx, &event, `SELECT user_id, action, entity_type, entity_id
		FROM audit_logs WHERE action = 'ambulance.create' AND entity_id = $1`, first.ID))
	require.Equal(t, adminID, event.ActorID)
	require.Equal(t, "ambulance.create", event.Action)
	require.Equal(t, "ambulance", event.EntityType)
	require.Equal(t, first.ID, event.EntityID)
	_, err = ByID(ctx, db, 999)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestAmbulanceNumberConflicts(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := availabilityUser(t, db, "fleetadmin", "admin", true)
	first, err := createAmbulance(t.Context(), db, adminID, CreateInput{UnitNumber: "001", PlateNumber: "PLATE-1"})
	require.NoError(t, err)
	second, err := createAmbulance(t.Context(), db, adminID, CreateInput{UnitNumber: "002", PlateNumber: "PLATE-2"})
	require.NoError(t, err)

	_, err = createAmbulance(t.Context(), db, adminID, CreateInput{UnitNumber: first.UnitNumber, PlateNumber: "PLATE-3"})
	require.ErrorIs(t, err, ErrConflict)
	_, err = createAmbulance(t.Context(), db, adminID, CreateInput{UnitNumber: "003", PlateNumber: first.PlateNumber})
	require.ErrorIs(t, err, ErrConflict)
	_, err = updateAmbulance(t.Context(), db, adminID, second.ID, UpdateInput{UnitNumber: &first.UnitNumber})
	require.ErrorIs(t, err, ErrConflict)
	_, err = updateAmbulance(t.Context(), db, adminID, second.ID, UpdateInput{PlateNumber: &first.PlateNumber})
	require.ErrorIs(t, err, ErrConflict)
	unchanged, err := ByID(t.Context(), db, second.ID)
	require.NoError(t, err)
	require.Equal(t, "002", unchanged.UnitNumber)
	require.Equal(t, "PLATE-2", unchanged.PlateNumber)
}

func TestOutOfServiceBlockedByActiveAssignment(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := availabilityUser(t, db, "fleetadmin", "admin", true)
	vehicle, err := createAmbulance(ctx, db, adminID, CreateInput{UnitNumber: "001", PlateNumber: "PLATE-1"})
	require.NoError(t, err)
	responderID := availabilityResponder(t, db, "assigned", true, "on_duty", vehicle.ID)
	insertAvailabilityAssignment(t, db, adminID, vehicle.ID, responderID, "active")

	status := "out_of_service"
	_, err = updateAmbulance(ctx, db, adminID, vehicle.ID, UpdateInput{OperationalStatus: &status})
	require.ErrorIs(t, err, ErrConflict)
	unchanged, err := ByID(ctx, db, vehicle.ID)
	require.NoError(t, err)
	require.Equal(t, "operational", unchanged.OperationalStatus)

	unit := "0001"
	updated, err := updateAmbulance(ctx, db, adminID, vehicle.ID, UpdateInput{UnitNumber: &unit})
	require.NoError(t, err)
	require.Equal(t, unit, updated.UnitNumber)

	_, err = db.ExecContext(ctx, `UPDATE dispatch_assignments SET status = 'completed', ended_at = statement_timestamp()
		WHERE status = 'active' AND ambulance_id = $1`, vehicle.ID)
	require.NoError(t, err)
	updated, err = updateAmbulance(ctx, db, adminID, vehicle.ID, UpdateInput{OperationalStatus: &status})
	require.NoError(t, err)
	require.Equal(t, "out_of_service", updated.OperationalStatus)

	var eventCount int
	require.NoError(t, db.GetContext(ctx, &eventCount, `SELECT count(*) FROM audit_logs
		WHERE entity_type = 'ambulance' AND entity_id = $1 AND action = 'ambulance.update'`, vehicle.ID))
	require.Equal(t, 2, eventCount)
}

func TestAmbulanceAuditFailureRollsBack(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := availabilityUser(t, db, "fleetadmin", "admin", true)
	vehicle, err := createAmbulance(t.Context(), db, adminID, CreateInput{UnitNumber: "001", PlateNumber: "PLATE-1"})
	require.NoError(t, err)
	rejectFleetAudit(t, db)

	unit := "002"
	_, err = updateAmbulance(t.Context(), db, adminID, vehicle.ID, UpdateInput{UnitNumber: &unit})
	require.Error(t, err)
	unchanged, err := ByID(t.Context(), db, vehicle.ID)
	require.NoError(t, err)
	require.Equal(t, "001", unchanged.UnitNumber)
}

func rejectFleetAudit(t *testing.T, db *sqlx.DB) {
	t.Helper()
	_, err := db.ExecContext(t.Context(), `CREATE FUNCTION reject_fleet_audit() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'rejected'; END $$`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `CREATE TRIGGER reject_fleet_audit BEFORE INSERT ON audit_logs
		FOR EACH ROW EXECUTE FUNCTION reject_fleet_audit()`)
	require.NoError(t, err)
}
