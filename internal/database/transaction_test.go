//go:build integration

package database

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func transactionDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db := migrationDB(t)
	require.NoError(t, Migrate(t.Context(), db))

	// Defer the uniqueness check so we can trigger a failure at commit.
	_, err := db.ExecContext(t.Context(), "CREATE TABLE tx_test (id int UNIQUE DEFERRABLE INITIALLY DEFERRED)")
	require.NoError(t, err)
	return db
}

func requireRowCount(t *testing.T, q sqlx.ExtContext, want int) {
	t.Helper()
	var count int
	require.NoError(t, sqlx.GetContext(t.Context(), q, &count, "SELECT count(*) FROM tx_test"))
	require.Equal(t, want, count)
}

func TestWithTxCommit(t *testing.T) {
	db := transactionDB(t)
	err := WithTx(t.Context(), db, func(tx *sqlx.Tx) error {
		_, err := tx.ExecContext(t.Context(), "INSERT INTO tx_test VALUES (1)")
		require.NoError(t, err)
		requireRowCount(t, tx, 1)
		requireRowCount(t, db, 0)
		return nil
	})
	require.NoError(t, err)
	requireRowCount(t, db, 1)
}

func TestWithTxRollbackOnError(t *testing.T) {
	db := transactionDB(t)
	want := errors.New("cancel operation")
	err := WithTx(t.Context(), db, func(tx *sqlx.Tx) error {
		_, err := tx.ExecContext(t.Context(), "INSERT INTO tx_test VALUES (1)")
		require.NoError(t, err)
		return want
	})
	require.ErrorIs(t, err, want)
	require.Zero(t, db.Stats().InUse)
	requireRowCount(t, db, 0)
}

func TestWithTxRollbackOnPanic(t *testing.T) {
	db := transactionDB(t)
	require.PanicsWithValue(t, "stop", func() {
		WithTx(t.Context(), db, func(tx *sqlx.Tx) error {
			_, err := tx.ExecContext(t.Context(), "INSERT INTO tx_test VALUES (1)")
			require.NoError(t, err)
			panic("stop")
		})
	})
	require.Zero(t, db.Stats().InUse)
	requireRowCount(t, db, 0)
}

func TestWithTxCommitError(t *testing.T) {
	db := transactionDB(t)
	err := WithTx(t.Context(), db, func(tx *sqlx.Tx) error {
		_, err := tx.ExecContext(t.Context(), "INSERT INTO tx_test VALUES (1), (1)")
		require.NoError(t, err)
		return nil
	})
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "23505", pgErr.Code)
	requireRowCount(t, db, 0)
}
