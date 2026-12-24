//go:build integration

package main

import (
	"testing"

	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestSeedAdmin(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	const email = "admin@example.org"
	const password = "demo password"

	require.NoError(t, seedAdmin(ctx, db, email, password))
	require.NoError(t, seedAdmin(ctx, db, email, password))

	var id int64
	var role, hash string
	var active bool
	require.NoError(t, db.QueryRowxContext(ctx, "SELECT id, role, password_hash, is_active FROM users WHERE email = $1", email).
		Scan(&id, &role, &hash, &active))
	require.Equal(t, int64(1), id)
	require.Equal(t, "admin", role)
	require.True(t, active)
	require.NotContains(t, hash, password)

	require.Error(t, seedAdmin(ctx, db, email, "another password"))
	require.Error(t, seedAdmin(ctx, db, email, "short"))

	var count int
	require.NoError(t, db.GetContext(ctx, &count, "SELECT count(*) FROM users"))
	require.Equal(t, 1, count)
}

func TestSeedAdminRejectsExistingOfficer(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ('Officer', 'admin@example.org', '123', 'unused', 'officer')`)
	require.NoError(t, err)
	require.Error(t, seedAdmin(ctx, db, "admin@example.org", "demo password"))
	var count int
	require.NoError(t, db.GetContext(ctx, &count, "SELECT count(*) FROM users"))
	require.Equal(t, 1, count)
}
