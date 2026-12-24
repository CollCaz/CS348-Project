//go:build integration

package auth

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChangePasswordRollsBackOnAuditFailure(t *testing.T) {
	db := sessionDB(t)
	ctx := t.Context()
	hash, err := HashPassword("old password")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE users SET password_hash = $1 WHERE id = 1", hash)
	require.NoError(t, err)
	token, _ := startSession(t, db, 1)
	_, err = db.ExecContext(ctx, "ALTER TABLE audit_logs ADD CHECK (false)")
	require.NoError(t, err)

	err = changePassword(ctx, db, 1, "old password", "new password")
	require.Error(t, err)
	var stored string
	require.NoError(t, db.GetContext(ctx, &stored, "SELECT password_hash FROM users WHERE id = 1"))
	require.Equal(t, hash, stored)
	user, err := SessionUser(ctx, db, token)
	require.NoError(t, err)
	require.Equal(t, int64(1), user.ID)
}

func TestChangePassword(t *testing.T) {
	db := sessionDB(t)
	ctx := t.Context()
	const current = " old password "
	const replacement = " new password "
	hash, err := HashPassword(current)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE users SET password_hash = $1 WHERE id = 1", hash)
	require.NoError(t, err)
	first, _ := startSession(t, db, 1)
	second, _ := startSession(t, db, 1)
	other, _ := startSession(t, db, 2)

	require.ErrorIs(t, changePassword(ctx, db, 1, "old password", replacement), errCurrentPassword)
	_, err = SessionUser(ctx, db, first)
	require.NoError(t, err)
	require.NoError(t, changePassword(ctx, db, 1, current, replacement))

	var stored string
	require.NoError(t, db.GetContext(ctx, &stored, "SELECT password_hash FROM users WHERE id = 1"))
	require.True(t, VerifyPassword(replacement, stored))
	require.False(t, VerifyPassword(current, stored))
	for _, token := range []string{first, second} {
		_, err = SessionUser(ctx, db, token)
		require.ErrorIs(t, err, sql.ErrNoRows)
	}
	_, err = SessionUser(ctx, db, other)
	require.NoError(t, err)

	var events []string
	require.NoError(t, db.SelectContext(ctx, &events, `SELECT action FROM audit_logs
		WHERE user_id = 1 AND entity_type = 'user' AND entity_id = 1`))
	require.Equal(t, []string{"user.change_password"}, events)
}
