//go:build integration

package auth

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func sessionDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db := testutil.NewDB(t)
	_, err := db.ExecContext(t.Context(), `INSERT INTO users (name, email, phone, password_hash, role) VALUES
		('Officer', 'officer@example.org', '123', 'unused', 'officer'),
		('Medic', 'medic@example.org', '456', 'unused', 'paramedic')`)
	require.NoError(t, err)
	return db
}

func startSession(t *testing.T, db *sqlx.DB, userID int64) (string, time.Time) {
	t.Helper()
	ctx := t.Context()
	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	token, expires, err := createSession(ctx, tx, userID, time.Hour)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	return token, expires
}

func TestSessionStorage(t *testing.T) {
	db := sessionDB(t)
	ctx := t.Context()
	token, expires := startSession(t, db, 1)
	secret, err := hex.DecodeString(token)
	require.NoError(t, err)
	require.Len(t, secret, 32)

	var hash string
	var created, storedExpiry time.Time
	err = db.QueryRowContext(ctx, "SELECT token_hash, created_at, expires_at FROM sessions").
		Scan(&hash, &created, &storedExpiry)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprintf("%x", sha256.Sum256([]byte(token))), hash)
	require.Equal(t, time.Hour, storedExpiry.Sub(created))
	require.True(t, expires.Equal(storedExpiry))

	user, err := SessionUser(ctx, db, token)
	require.NoError(t, err)
	require.Equal(t, User{ID: 1, Role: "officer"}, user)
	for _, invalid := range []string{"", hash, token + "x"} {
		_, err := SessionUser(ctx, db, invalid)
		require.ErrorIs(t, err, sql.ErrNoRows)
	}
}

func TestSessionCreationRollback(t *testing.T) {
	db := sessionDB(t)
	ctx := t.Context()
	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()

	for _, ttl := range []time.Duration{0, -time.Second} {
		token, _, err := createSession(ctx, tx, 1, ttl)
		require.Error(t, err)
		require.Empty(t, token)
	}
	token, _, err := createSession(ctx, tx, 1, time.Hour)
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())
	_, err = SessionUser(ctx, db, token)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestExpiredSession(t *testing.T) {
	db := sessionDB(t)
	ctx := t.Context()
	token, _ := startSession(t, db, 1)
	_, err := db.ExecContext(ctx, "UPDATE sessions SET expires_at = now()")
	require.NoError(t, err)
	_, err = SessionUser(ctx, db, token)
	require.ErrorIs(t, err, sql.ErrNoRows)

	startSession(t, db, 2)
	var count int
	require.NoError(t, db.GetContext(ctx, &count, "SELECT count(*) FROM sessions WHERE user_id = 1"))
	require.Zero(t, count)
}

func TestDisabledUserSessions(t *testing.T) {
	db := sessionDB(t)
	ctx := t.Context()
	token, _ := startSession(t, db, 1)
	_, err := db.ExecContext(ctx, "UPDATE users SET is_active = false WHERE id = 1")
	require.NoError(t, err)
	_, err = SessionUser(ctx, db, token)
	require.ErrorIs(t, err, sql.ErrNoRows)

	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	token, _, err = createSession(ctx, tx, 1, time.Hour)
	require.ErrorIs(t, err, sql.ErrNoRows)
	require.Empty(t, token)
}

func TestSessionRevocation(t *testing.T) {
	db := sessionDB(t)
	ctx := t.Context()
	first, _ := startSession(t, db, 1)
	second, _ := startSession(t, db, 1)
	other, _ := startSession(t, db, 2)
	require.NotEqual(t, first, second)

	require.NoError(t, deleteSession(ctx, db, first))
	_, err := SessionUser(ctx, db, first)
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = SessionUser(ctx, db, second)
	require.NoError(t, err)
	third, _ := startSession(t, db, 1)

	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, RevokeSessions(ctx, tx, 1))
	require.NoError(t, tx.Rollback())
	_, err = SessionUser(ctx, db, second)
	require.NoError(t, err)

	tx, err = db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, RevokeSessions(ctx, tx, 1))
	require.NoError(t, tx.Commit())
	for _, token := range []string{second, third} {
		_, err := SessionUser(ctx, db, token)
		require.ErrorIs(t, err, sql.ErrNoRows)
	}
	_, err = SessionUser(ctx, db, other)
	require.NoError(t, err)
}
