//go:build integration

package users

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestCreateUserAndList(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)

	created, err := createUser(ctx, db, adminID, CreateInput{
		Name: "  Medic One  ", Email: " MEDIC@example.test ", Phone: "+1 555-0100", Password: "medic pass 1", Role: "paramedic",
	})
	require.NoError(t, err)
	require.Equal(t, "medic@example.test", created.Email)
	require.NotNil(t, created.Responder)
	require.Equal(t, "off_duty", created.Responder.DutyStatus)
	require.Nil(t, created.Responder.Ambulance)

	encoded, err := json.Marshal(created)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "password")
	require.NotContains(t, string(encoded), "hash")

	_, err = createUser(ctx, db, adminID, CreateInput{
		Name: "Officer One", Email: "officer@example.test", Phone: "555-0101", Password: "officer pass 1", Role: "officer",
	})
	require.NoError(t, err)

	items, total, err := listUsers(ctx, db, "paramedic", nil, 1, 20)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, created.ID, items[0].ID)
	require.NotNil(t, items[0].Responder)
	items, total, err = listUsers(ctx, db, "admin", ptr(false), 1, 20)
	require.NoError(t, err)
	require.Zero(t, total)
	require.NotNil(t, items)

	var auditCount int
	require.NoError(t, db.GetContext(ctx, &auditCount, "SELECT count(*) FROM audit_logs WHERE action = 'user.create'"))
	require.Equal(t, 2, auditCount)
	var event struct {
		ActorID    int64  `db:"user_id"`
		Action     string `db:"action"`
		EntityType string `db:"entity_type"`
		EntityID   int64  `db:"entity_id"`
	}
	require.NoError(t, db.GetContext(ctx, &event, `SELECT user_id, action, entity_type, entity_id
		FROM audit_logs WHERE action = 'user.create' AND entity_id = $1`, created.ID))
	require.Equal(t, adminID, event.ActorID)
	require.Equal(t, "user.create", event.Action)
	require.Equal(t, "user", event.EntityType)
	require.Equal(t, created.ID, event.EntityID)
}

func TestCreateUserNormalizesDuplicateEmail(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
	input := CreateInput{Name: "Medic One", Email: "medic@example.test", Phone: "555-0100", Password: "medic pass 1", Role: "paramedic"}
	_, err := createUser(t.Context(), db, adminID, input)
	require.NoError(t, err)
	input.Email = " MEDIC@EXAMPLE.TEST "
	_, err = createUser(t.Context(), db, adminID, input)
	require.ErrorIs(t, err, ErrConflict)
	var users, profiles int
	require.NoError(t, db.Get(&users, "SELECT count(*) FROM users"))
	require.NoError(t, db.Get(&profiles, "SELECT count(*) FROM responder_profiles"))
	require.Equal(t, 2, users)
	require.Equal(t, 1, profiles)
}

func TestCreateUserRollsBackProfileAndAuditFailures(t *testing.T) {
	for _, failAt := range []string{"profile", "audit"} {
		t.Run(failAt, func(t *testing.T) {
			db := testutil.NewDB(t)
			adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
			if failAt == "profile" {
				rejectInsert(t, db, "responder_profiles", "reject_profile")
			} else {
				rejectInsert(t, db, "audit_logs", "reject_audit")
			}
			_, err := createUser(t.Context(), db, adminID, CreateInput{
				Name: "Medic", Email: "medic@example.test", Phone: "555-0100", Password: "medic pass 1", Role: "paramedic",
			})
			require.Error(t, err)
			var count int
			require.NoError(t, db.Get(&count, "SELECT count(*) FROM users WHERE email = 'medic@example.test'"))
			require.Zero(t, count)
		})
	}
}

func TestResetAndDeactivateRevokeOnlyTargetSessions(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
	targetID := addUser(t, db, "Officer", "officer@example.test", "officer", true)
	otherID := addUser(t, db, "Other", "other@example.test", "officer", true)
	oldHash, err := auth.HashPassword("old password 1")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE users SET password_hash = $2 WHERE id = $1", targetID, oldHash)
	require.NoError(t, err)
	addSession(t, db, targetID, "target-reset")
	addSession(t, db, otherID, "other-reset")

	require.NoError(t, resetPassword(ctx, db, adminID, targetID, "new password 1"))
	var hash string
	require.NoError(t, db.GetContext(ctx, &hash, "SELECT password_hash FROM users WHERE id = $1", targetID))
	require.True(t, auth.VerifyPassword("new password 1", hash))
	require.False(t, auth.VerifyPassword("old password 1", hash))
	require.Equal(t, 0, sessionCount(t, db, targetID))
	require.Equal(t, 1, sessionCount(t, db, otherID))

	addSession(t, db, targetID, "target-disable")
	updated, err := updateUser(ctx, db, adminID, targetID, UpdateInput{IsActive: ptr(false)})
	require.NoError(t, err)
	require.False(t, updated.IsActive)
	require.Equal(t, 0, sessionCount(t, db, targetID))
	require.Equal(t, 1, sessionCount(t, db, otherID))
}

func TestUpdateKeepsOmittedFieldsAndRejectsDuplicateEmail(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
	targetID := addUser(t, db, "Officer", "officer@example.test", "officer", true)
	otherID := addUser(t, db, "Other", "other@example.test", "officer", true)

	updated, err := updateUser(t.Context(), db, adminID, targetID, UpdateInput{Name: ptr("  Updated Officer  ")})
	require.NoError(t, err)
	require.Equal(t, "Updated Officer", updated.Name)
	require.Equal(t, "officer@example.test", updated.Email)
	require.Equal(t, "555-0100", updated.Phone)
	require.True(t, updated.IsActive)

	_, err = updateUser(t.Context(), db, adminID, otherID, UpdateInput{Email: ptr(" OFFICER@EXAMPLE.TEST ")})
	require.ErrorIs(t, err, ErrConflict)
	unchanged, err := userByID(t.Context(), db, otherID)
	require.NoError(t, err)
	require.Equal(t, "other@example.test", unchanged.Email)
}

func TestParamedicAllocationAndLookup(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
	medicID := addUser(t, db, "Medic", "medic@example.test", "paramedic", true)
	otherMedicID := addUser(t, db, "Other Medic", "other-medic@example.test", "paramedic", true)
	officerID := addUser(t, db, "Officer", "officer@example.test", "officer", true)
	firstID := addAmbulance(t, db)
	secondID := addAmbulanceWithUnit(t, db, "UNIT-2", "PLATE-2")
	var profileID int64
	require.NoError(t, db.GetContext(ctx, &profileID, "SELECT id FROM responder_profiles WHERE user_id = $1", medicID))
	require.NotEqual(t, medicID, profileID)

	updated, err := updateUser(ctx, db, adminID, medicID, UpdateInput{AmbulanceID: ptr(firstID)})
	require.NoError(t, err)
	require.NotNil(t, updated.Responder)
	require.Equal(t, profileID, updated.Responder.ID)
	require.Equal(t, firstID, updated.Responder.Ambulance.ID)

	responder, err := ResponderForUser(ctx, db, medicID)
	require.NoError(t, err)
	require.Equal(t, profileID, responder.ID)
	require.Equal(t, "UNIT-1", responder.Ambulance.UnitNumber)
	_, err = ResponderForUser(ctx, db, adminID)
	require.ErrorIs(t, err, sql.ErrNoRows)

	updated, err = updateUser(ctx, db, adminID, medicID, UpdateInput{Name: ptr("Updated Medic")})
	require.NoError(t, err)
	require.Equal(t, firstID, updated.Responder.Ambulance.ID)

	updated, err = updateUser(ctx, db, adminID, medicID, UpdateInput{AmbulanceID: ptr(secondID)})
	require.NoError(t, err)
	require.Equal(t, secondID, updated.Responder.Ambulance.ID)
	_, err = updateUser(ctx, db, adminID, otherMedicID, UpdateInput{AmbulanceID: ptr(secondID)})
	require.ErrorIs(t, err, ErrConflict)
	_, err = updateUser(ctx, db, adminID, otherMedicID, UpdateInput{AmbulanceID: ptr(int64(9999))})
	require.ErrorIs(t, err, errAmbulanceNotFound)
	_, err = updateUser(ctx, db, adminID, officerID, UpdateInput{AmbulanceID: ptr(firstID)})
	require.ErrorIs(t, err, errInvalidInput)

	var clear UpdateInput
	require.NoError(t, jsonDecode(`{"ambulance_id":null}`, &clear))
	updated, err = updateUser(ctx, db, adminID, medicID, clear)
	require.NoError(t, err)
	require.Nil(t, updated.Responder.Ambulance)

	items, total, err := listUsers(ctx, db, "paramedic", nil, 1, 20)
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Len(t, items, 2)
	for _, item := range items {
		require.NotNil(t, item.Responder)
	}
	var auditRows int
	require.NoError(t, db.GetContext(ctx, &auditRows, `SELECT count(*) FROM audit_logs
		WHERE user_id = $1 AND action = 'user.update' AND entity_id = $2`, adminID, medicID))
	require.Equal(t, 4, auditRows)
}

func TestDutyAndAllocationBlockedByActiveAssignment(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
	medicID := addUser(t, db, "Medic", "medic@example.test", "paramedic", true)
	firstID := addAmbulance(t, db)
	secondID := addAmbulanceWithUnit(t, db, "UNIT-2", "PLATE-2")
	var profileID int64
	require.NoError(t, db.GetContext(ctx, &profileID, "SELECT id FROM responder_profiles WHERE user_id = $1", medicID))

	_, err := updateUser(ctx, db, adminID, medicID, UpdateInput{AmbulanceID: ptr(firstID)})
	require.NoError(t, err)
	responder, err := setDuty(ctx, db, medicID, DutyInput{DutyStatus: "on_duty"})
	require.NoError(t, err)
	require.Equal(t, "on_duty", responder.DutyStatus)
	assignmentFixture(t, db, adminID, profileID, firstID)

	_, err = updateUser(ctx, db, adminID, medicID, UpdateInput{AmbulanceID: ptr(secondID)})
	require.ErrorIs(t, err, ErrConflict)
	_, err = updateUser(ctx, db, adminID, medicID, UpdateInput{ambulanceIDSet: true})
	require.ErrorIs(t, err, ErrConflict)
	_, err = setDuty(ctx, db, medicID, DutyInput{DutyStatus: "off_duty"})
	require.ErrorIs(t, err, ErrConflict)

	_, err = db.ExecContext(ctx, `UPDATE dispatch_assignments SET status = 'completed', ended_at = statement_timestamp()
		WHERE responder_id = $1 AND status = 'active'`, profileID)
	require.NoError(t, err)
	responder, err = setDuty(ctx, db, medicID, DutyInput{DutyStatus: "off_duty"})
	require.NoError(t, err)
	require.Equal(t, "off_duty", responder.DutyStatus)
	require.Equal(t, firstID, responder.Ambulance.ID)

	_, err = updateUser(ctx, db, adminID, medicID, UpdateInput{ambulanceIDSet: true})
	require.NoError(t, err)
	responder, err = ResponderForUser(ctx, db, medicID)
	require.NoError(t, err)
	require.Nil(t, responder.Ambulance)
	var assignmentCount int
	require.NoError(t, db.GetContext(ctx, &assignmentCount, "SELECT count(*) FROM dispatch_assignments WHERE responder_id = $1 AND status = 'completed'", profileID))
	require.Equal(t, 1, assignmentCount)
	var dutyAudits int
	require.NoError(t, db.GetContext(ctx, &dutyAudits, `SELECT count(*) FROM audit_logs
		WHERE user_id = $1 AND action = 'responder.duty' AND entity_type = 'responder' AND entity_id = $2`, medicID, profileID))
	require.Equal(t, 2, dutyAudits)
}

func TestConcurrentAllocationOfOneAmbulance(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
	firstID := addUser(t, db, "First Medic", "first@example.test", "paramedic", true)
	secondID := addUser(t, db, "Second Medic", "second@example.test", "paramedic", true)
	ambulanceID := addAmbulance(t, db)
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, userID := range []int64{firstID, secondID} {
		wg.Add(1)
		go func(userID int64) {
			defer wg.Done()
			<-start
			_, err := updateUser(t.Context(), db, adminID, userID, UpdateInput{AmbulanceID: ptr(ambulanceID)})
			results <- err
		}(userID)
	}
	close(start)
	wg.Wait()
	close(results)
	successes, conflicts := 0, 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, conflicts)
	var allocated int
	require.NoError(t, db.Get(&allocated, "SELECT count(*) FROM responder_profiles WHERE ambulance_id = $1", ambulanceID))
	require.Equal(t, 1, allocated)
}

func TestDisableBusyParamedicConflictsWithoutRevokingSessions(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
	medicID := addUser(t, db, "Medic", "medic@example.test", "paramedic", true)
	ambulanceID := addAmbulance(t, db)
	var responderID int64
	require.NoError(t, db.GetContext(ctx, &responderID, "UPDATE responder_profiles SET ambulance_id = $2, duty_status = 'on_duty' WHERE user_id = $1 RETURNING id", medicID, ambulanceID))
	assignmentFixture(t, db, adminID, responderID, ambulanceID)
	addSession(t, db, medicID, "busy-medic")

	_, err := updateUser(ctx, db, adminID, medicID, UpdateInput{IsActive: ptr(false)})
	require.ErrorIs(t, err, ErrConflict)
	require.Equal(t, 1, sessionCount(t, db, medicID))
	var active bool
	require.NoError(t, db.GetContext(ctx, &active, "SELECT is_active FROM users WHERE id = $1", medicID))
	require.True(t, active)
}

func TestLastActiveAdminConcurrentDeactivation(t *testing.T) {
	db := testutil.NewDB(t)
	first := addUser(t, db, "First", "first@example.test", "admin", true)
	second := addUser(t, db, "Second", "second@example.test", "admin", true)
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, target := range []struct{ actor, id int64 }{{first, first}, {second, second}} {
		wg.Add(1)
		go func(actorID, targetID int64) {
			defer wg.Done()
			<-start
			_, err := updateUser(t.Context(), db, actorID, targetID, UpdateInput{IsActive: ptr(false)})
			results <- err
		}(target.actor, target.id)
	}
	close(start)
	wg.Wait()
	close(results)

	successes, conflicts := 0, 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, conflicts)
	var active int
	require.NoError(t, db.Get(&active, "SELECT count(*) FROM users WHERE role = 'admin' AND is_active"))
	require.Equal(t, 1, active)
}

func TestUpdateAndResetReturnNotFound(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := addUser(t, db, "Admin", "admin@example.test", "admin", true)
	_, err := updateUser(t.Context(), db, adminID, 99, UpdateInput{Name: ptr("Missing")})
	require.ErrorIs(t, err, sql.ErrNoRows)
	require.ErrorIs(t, resetPassword(t.Context(), db, adminID, 99, "new password 1"), sql.ErrNoRows)
}

func addUser(t *testing.T, db *sqlx.DB, name, email, role string, active bool) int64 {
	t.Helper()
	var id int64
	err := db.GetContext(t.Context(), &id, `INSERT INTO users (name, email, phone, password_hash, role, is_active)
		VALUES ($1, $2, '555-0100', 'unused', $3, $4) RETURNING id`, name, email, role, active)
	require.NoError(t, err)
	if role == "paramedic" {
		_, err = db.ExecContext(t.Context(), "INSERT INTO responder_profiles (user_id) VALUES ($1)", id)
		require.NoError(t, err)
	}
	return id
}

func addAmbulance(t *testing.T, db *sqlx.DB) int64 {
	t.Helper()
	var id int64
	require.NoError(t, db.GetContext(t.Context(), &id, `INSERT INTO ambulances
		(unit_number, plate_number) VALUES ('UNIT-1', 'PLATE-1') RETURNING id`))
	return id
}

func addAmbulanceWithUnit(t *testing.T, db *sqlx.DB, unit, plate string) int64 {
	t.Helper()
	var id int64
	require.NoError(t, db.GetContext(t.Context(), &id, `INSERT INTO ambulances (unit_number, plate_number)
		VALUES ($1, $2) RETURNING id`, unit, plate))
	return id
}

func assignmentFixture(t *testing.T, db *sqlx.DB, actorID, responderID, ambulanceID int64) {
	t.Helper()
	var reportID int64
	require.NoError(t, db.GetContext(t.Context(), &reportID, `INSERT INTO emergency_reports
		(reference, contact_phone, category, description) VALUES
		('00000000-0000-4000-8000-000000000001', '555-0100', 'injury', 'Test report') RETURNING id`))
	_, err := db.ExecContext(t.Context(), `INSERT INTO dispatch_assignments
		(report_id, ambulance_id, responder_id, assigned_by, status) VALUES ($1, $2, $3, $4, 'active')`,
		reportID, ambulanceID, responderID, actorID)
	require.NoError(t, err)
}

func addSession(t *testing.T, db *sqlx.DB, userID int64, key string) {
	t.Helper()
	_, err := db.ExecContext(t.Context(), "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, now() + interval '1 hour')", key, userID)
	require.NoError(t, err)
}

func sessionCount(t *testing.T, db *sqlx.DB, userID int64) int {
	t.Helper()
	var count int
	require.NoError(t, db.GetContext(t.Context(), &count, "SELECT count(*) FROM sessions WHERE user_id = $1", userID))
	return count
}

func rejectInsert(t *testing.T, db *sqlx.DB, table, trigger string) {
	t.Helper()
	function := "reject_" + table
	_, err := db.ExecContext(t.Context(), fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'rejected'; END $$`, function))
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), fmt.Sprintf("CREATE TRIGGER %s BEFORE INSERT ON %s FOR EACH ROW EXECUTE FUNCTION %s()", trigger, table, function))
	require.NoError(t, err)
}

func ptr[T any](value T) *T { return &value }
