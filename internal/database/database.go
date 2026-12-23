package database

import (
	"context"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func Open(ctx context.Context, databaseURL string) (*sqlx.DB, error) {
	db, err := sqlx.Open("pgx", databaseURL)
	if err != nil {
		return nil, errors.New("cannot open PostgreSQL pool")
	}
	db.SetMaxOpenConns(10)

	// Compose waits for PostgreSQL. Verify the application credentials too.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		// Driver errors may include connection details.
		return nil, errors.New("cannot connect to PostgreSQL, check DATABASE_URL and database availability")
	}
	return db, nil
}

// WithTx commits when fn succeeds and rolls back if fn returns an error or panics.
func WithTx(ctx context.Context, db *sqlx.DB, fn func(*sqlx.Tx) error) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
