//go:build integration

package auth

import (
	"database/sql"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestAuthenticate(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	const password = " test password "
	hash, err := HashPassword(password)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role, is_active) VALUES
		('Officer', 'officer@example.org', '123', $1, 'officer', true),
		('Inactive', 'inactive@example.org', '456', $1, 'admin', false)`, hash)
	require.NoError(t, err)

	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	id, err := authenticate(ctx, tx, " Officer@Example.org ", password)
	require.NoError(t, err)
	require.Equal(t, int64(1), id)
	_, err = authenticate(ctx, tx, "officer@example.org", "test password")
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = authenticate(ctx, tx, "inactive@example.org", password)
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = authenticate(ctx, tx, "missing@example.org", password)
	require.ErrorIs(t, err, sql.ErrNoRows)
}
