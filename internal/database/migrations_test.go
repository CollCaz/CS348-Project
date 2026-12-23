//go:build integration

package database

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

// The migration test needs an empty schema so it can also check rollback.
func migrationDB(t *testing.T) *sqlx.DB {
	t.Helper()
	testURL := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, testURL, "set TEST_DATABASE_URL to the dedicated ambulance_test database")
	require.NotEmpty(t, os.Getenv("DATABASE_URL"), "set DATABASE_URL to the application database")
	cfg, err := pgx.ParseConfig(testURL)
	require.NoError(t, err)
	app, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	require.NoError(t, err)
	require.Equal(t, "ambulance_test", cfg.Database)
	require.NotEqual(t, app.Database, cfg.Database)

	ctx := t.Context()
	admin, err := pgx.ConnectConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(func() { admin.Close(context.Background()) })
	var database string
	require.NoError(t, admin.QueryRow(ctx, "SELECT current_database()").Scan(&database))
	require.Equal(t, cfg.Database, database)

	var suffix [12]byte
	rand.Read(suffix[:])
	schema := fmt.Sprintf("test_%x", suffix)
	quoted := pgx.Identifier{schema}.Sanitize()
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+quoted)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := admin.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE")
		require.NoError(t, err)
	})

	cfg.RuntimeParams["search_path"] = schema
	db := sqlx.NewDb(stdlib.OpenDB(*cfg), "pgx")
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	var current string
	require.NoError(t, db.GetContext(ctx, &current, "SELECT current_schema()"))
	require.Equal(t, schema, current)
	return db
}

func TestInitialMigration(t *testing.T) {
	db := migrationDB(t)
	ctx := t.Context()
	require.NoError(t, Migrate(ctx, db))

	tables := []string{
		"users", "ambulances", "responder_profiles", "emergency_reports",
		"report_locations", "dispatch_assignments", "status_history", "notifications",
		"blood_donation_requests", "audit_logs", "sessions", "goose_db_version",
	}
	checkTables := func(want []string) {
		t.Helper()
		var got []string
		require.NoError(t, db.SelectContext(ctx, &got,
			"SELECT tablename FROM pg_tables WHERE schemaname = current_schema()"))
		require.ElementsMatch(t, want, got)
	}
	checkTables(tables)
	const insert = `INSERT INTO emergency_reports (reference, contact_phone, category, description)
		VALUES ($1, '123', 'other', 'Test report')`
	const ref = "12345678-1234-4123-8123-123456789abc"
	_, err := db.ExecContext(ctx, insert, ref)
	require.NoError(t, err)
	require.NoError(t, Migrate(ctx, db))
	var status string
	require.NoError(t, db.GetContext(ctx, &status,
		"SELECT status FROM emergency_reports WHERE reference = $1", ref))
	require.Equal(t, "pending", status)

	provider, err := migrationProvider(db)
	require.NoError(t, err)
	_, err = provider.Down(ctx)
	require.NoError(t, err)
	checkTables([]string{"goose_db_version"})
	require.NoError(t, Migrate(ctx, db))
	checkTables(tables)
}

func TestSchemaConstraints(t *testing.T) {
	db := migrationDB(t)
	ctx := t.Context()
	require.NoError(t, Migrate(ctx, db))
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := db.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	reject := func(code, query string, args ...any) {
		t.Helper()
		_, err := db.ExecContext(ctx, query, args...)
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, code, pgErr.Code, query)
	}
	const (
		notNull    = "23502"
		foreignKey = "23503"
		unique     = "23505"
		check      = "23514"
	)

	exec(`INSERT INTO users (name, email, phone, password_hash, role) VALUES
		('Officer', 'o@example.org', '123', 'hash', 'officer'),
		('Medic A', 'a@example.org', '123', 'hash', 'paramedic'),
		('Medic B', 'b@example.org', '123', 'hash', 'paramedic')`)
	reject(check, "UPDATE users SET email = 'O@example.org' WHERE id = 1")
	reject(unique, "UPDATE users SET email = 'a@example.org' WHERE id = 1")
	exec("INSERT INTO ambulances (unit_number, plate_number) VALUES ('A', '01'), ('B', '02')")
	reject(check, "UPDATE ambulances SET latitude = 0")
	reject(check, "UPDATE ambulances SET latitude = 91, longitude = 0, location_updated_at = now()")
	exec("INSERT INTO responder_profiles (user_id, ambulance_id) VALUES (2, 1), (3, 2)")
	reject(unique, "UPDATE responder_profiles SET ambulance_id = 1 WHERE user_id = 3")

	const report = `INSERT INTO emergency_reports (reference, contact_phone, category, description)
		VALUES ($1, '123', 'other', 'Test report')`
	const first = "12345678-1234-4123-8123-123456789abc"
	exec(report, first)
	exec(report, "12345678-1234-4123-8123-123456789abd")
	reject(unique, report, first)
	reject(notNull, `INSERT INTO emergency_reports (contact_phone, category, description)
		VALUES ('123', 'other', 'Test report')`)
	exec("INSERT INTO report_locations (report_id, latitude, longitude, source) VALUES (1, 0, 0, 'gps')")
	reject(check, "UPDATE report_locations SET longitude = 181")
	reject(check, "UPDATE report_locations SET accuracy = 'NaN'")
	reject(foreignKey, "INSERT INTO status_history (report_id, status) VALUES (999, 'pending')")
	exec("INSERT INTO status_history (report_id, status) VALUES (1, 'pending')")
	reject(check, "UPDATE emergency_reports SET status = 'reviewed'")
	reject(check, "UPDATE emergency_reports SET priority = 'low'")
	exec("UPDATE emergency_reports SET status = 'cancelled' WHERE id = 2")
	exec(`UPDATE emergency_reports SET status = 'assigned', priority = 'high',
		reviewed_by = 1, reviewed_at = now() WHERE id = 1`)

	const assign = `INSERT INTO dispatch_assignments (report_id, ambulance_id, responder_id, assigned_by, status)
		VALUES ($1, $2, $3, 1, 'active')`
	exec(assign, 1, 1, 1)
	reject(unique, assign, 1, 2, 2)
	reject(unique, assign, 2, 1, 2)
	reject(unique, assign, 2, 2, 1)
	reject(check, "UPDATE dispatch_assignments SET status = 'cancelled'")
	exec("UPDATE dispatch_assignments SET status = 'cancelled', ended_at = now()")
	exec(assign, 1, 1, 1)
}
