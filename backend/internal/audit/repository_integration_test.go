//go:build integration

package audit

import (
	"testing"

	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestAppend(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ('Admin', 'admin@example.org', '123', 'unused', 'admin')`)
	require.NoError(t, err)

	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, Append(ctx, tx, 1, "user.update", "user", 42))
	require.NoError(t, tx.Commit())

	tx, err = db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, Append(ctx, tx, 1, "ambulance.update", "ambulance", 7))
	require.Error(t, Append(ctx, tx, 99, "user.update", "user", 42))
	require.NoError(t, tx.Rollback())

	var rows []event
	require.NoError(t, db.SelectContext(ctx, &rows, "SELECT * FROM audit_logs"))
	require.Len(t, rows, 1)
	require.Equal(t, int64(1), rows[0].UserID)
	require.Equal(t, "user.update", rows[0].Action)
	require.Equal(t, "user", rows[0].EntityType)
	require.Equal(t, int64(42), rows[0].EntityID)
	require.False(t, rows[0].CreatedAt.IsZero())
}

func TestFilterActor(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role) VALUES
		('Admin', 'admin@example.org', '123', 'unused', 'admin'),
		('Officer', 'officer@example.org', '456', 'unused', 'officer')`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO audit_logs (user_id, action, entity_type, entity_id) VALUES
		(1, 'user.update', 'user', 2), (2, 'report.review', 'report', 1)`)
	require.NoError(t, err)
	items, total, err := list(ctx, db, filters{actorID: 1}, 1, 20)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, items, 1)
	require.Equal(t, int64(2), items[0].EntityID)
}
