package database

import (
	"context"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestOpenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	db, err := Open(ctx, "postgres://user:secret@db/ambulance")
	require.Error(t, err)
	require.Nil(t, db)
}

func TestOpenRedactsDriverErrors(t *testing.T) {
	for _, dsn := range []string{
		"postgres://user:secret@db:bad/ambulance",
		"postgres://user:secret@db/ambulance?sslmode=invalid",
	} {
		db, err := Open(t.Context(), dsn)
		require.ErrorContains(t, err, "DATABASE_URL")
		require.NotContains(t, err.Error(), "secret")
		require.Nil(t, db)
	}
}

func TestWithTxCancelledBeforeBegin(t *testing.T) {
	db, err := sqlx.Open("pgx", "")
	require.NoError(t, err)
	defer db.Close()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err = WithTx(ctx, db, func(*sqlx.Tx) error {
		t.Fatal("callback ran after cancellation")
		return nil
	})
	require.ErrorIs(t, err, context.Canceled)
}
