//go:build integration

package testutil

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewDBIsolation(t *testing.T) {
	first := NewDB(t)
	ctx := t.Context()
	const insert = "INSERT INTO ambulances (unit_number, plate_number) VALUES ('A', $1)"
	_, err := first.ExecContext(ctx, insert, "01")
	require.NoError(t, err)

	var firstSchema, secondSchema string
	require.NoError(t, first.GetContext(ctx, &firstSchema, "SELECT current_schema()"))
	t.Run("independent schema", func(t *testing.T) {
		second := NewDB(t)
		ctx := t.Context()
		require.NoError(t, second.GetContext(ctx, &secondSchema, "SELECT current_schema()"))
		require.NotEqual(t, firstSchema, secondSchema)

		var count int
		require.NoError(t, second.GetContext(ctx, &count, "SELECT count(*) FROM ambulances"))
		require.Zero(t, count)
		_, err := second.ExecContext(ctx, insert, "02")
		require.NoError(t, err)
	})

	var removed bool
	require.NoError(t, first.GetContext(ctx, &removed, "SELECT to_regnamespace($1) IS NULL", secondSchema))
	require.True(t, removed)
	var plate string
	require.NoError(t, first.GetContext(ctx, &plate, "SELECT plate_number FROM ambulances WHERE unit_number = 'A'"))
	require.Equal(t, "01", plate)
}

func TestNewDBPoolConnections(t *testing.T) {
	db := NewDB(t)
	ctx := t.Context()
	// Hold one connection so the pool has to open another.
	conn, err := db.Connx(ctx)
	require.NoError(t, err)
	defer conn.Close()

	var schema, path string
	require.NoError(t, conn.GetContext(ctx, &schema, "SELECT current_schema()"))
	require.NoError(t, db.GetContext(ctx, &path, "SHOW search_path"))
	require.Equal(t, schema, path)
}
