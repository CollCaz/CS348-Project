package database

import (
	"context"

	"github.com/CollCaz/CS348-Project/migrations"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
)

func migrationProvider(db *sqlx.DB) (*goose.Provider, error) {
	return goose.NewProvider(goose.DialectPostgres, db.DB, migrations.Files,
		goose.WithDisableGlobalRegistry(true))
}

func Migrate(ctx context.Context, db *sqlx.DB) error {
	provider, err := migrationProvider(db)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
