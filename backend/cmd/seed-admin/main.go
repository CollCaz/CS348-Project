package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/database"
	"github.com/jmoiron/sqlx"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL")))
	password := os.Getenv("SEED_ADMIN_PASSWORD")
	if !validEmail(email) || password == "" {
		return errors.New("set a valid SEED_ADMIN_EMAIL and non-empty SEED_ADMIN_PASSWORD")
	}
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		slog.Error("apply database migrations", "error", err)
		return errors.New("cannot apply database migrations")
	}
	return seedAdmin(ctx, db, email, password)
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

func seedAdmin(ctx context.Context, db *sqlx.DB, email, password string) error {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return errors.New("SEED_ADMIN_PASSWORD must be 8 to 128 characters and cannot be blank")
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existing struct {
		ID     int64  `db:"id"`
		Hash   string `db:"password_hash"`
		Role   string `db:"role"`
		Active bool   `db:"is_active"`
	}
	err = tx.GetContext(ctx, &existing, "SELECT id, password_hash, role, is_active FROM users WHERE email = $1 FOR UPDATE", email)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role)
			VALUES ('Administrator', $1, '000', $2, 'admin')`, email, hash)
		if err != nil {
			return fmt.Errorf("create administrator account: %w", err)
		}
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	if existing.Role != "admin" || !existing.Active || !auth.VerifyPassword(password, existing.Hash) {
		return errors.New("email already belongs to a different or inactive account")
	}
	return tx.Commit()
}
