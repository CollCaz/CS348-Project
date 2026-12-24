//go:build integration

package testutil

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/CollCaz/CS348-Project/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

// NewDB runs the real migrations in a fresh schema and removes it after the test.
func NewDB(t *testing.T) *sqlx.DB {
	t.Helper()
	testURL := os.Getenv("TEST_DATABASE_URL")
	appURL := os.Getenv("DATABASE_URL")
	require.NotEmpty(t, testURL, "set TEST_DATABASE_URL to the dedicated ambulance_test database")
	require.NotEmpty(t, appURL, "set DATABASE_URL to the application database")
	cfg, err := pgx.ParseConfig(testURL)
	if err != nil {
		t.Fatal("invalid TEST_DATABASE_URL")
	}
	app, err := pgx.ParseConfig(appURL)
	if err != nil {
		t.Fatal("invalid DATABASE_URL")
	}
	require.Equal(t, "ambulance_test", cfg.Database, "TEST_DATABASE_URL must point to ambulance_test")
	require.NotEqual(t, app.Database, cfg.Database, "the test and application databases must be different")

	ctx := t.Context()
	admin, err := pgx.ConnectConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close(context.Background())) })
	var name string
	require.NoError(t, admin.QueryRow(ctx, "SELECT current_database()").Scan(&name))
	require.Equal(t, cfg.Database, name)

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

	// Set the search path on every connection the pool opens.
	cfg.RuntimeParams["search_path"] = schema
	db := sqlx.NewDb(stdlib.OpenDB(*cfg), "pgx")
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	var current string
	require.NoError(t, db.GetContext(ctx, &current, "SELECT current_schema()"))
	require.Equal(t, schema, current)
	require.NoError(t, database.Migrate(ctx, db))
	return db
}
