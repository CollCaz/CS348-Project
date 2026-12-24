package auth

import (
	"context"
	"database/sql"
	"strings"

	"github.com/jmoiron/sqlx"
)

// Keep the account locked until the session is stored so a password reset cannot race login.
func authenticate(ctx context.Context, tx *sqlx.Tx, email, password string) (int64, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var id int64
	var hash string
	err := tx.QueryRowContext(ctx, `SELECT id, password_hash FROM users
		WHERE email = $1 AND is_active FOR UPDATE`, email).Scan(&id, &hash)
	if err != nil {
		return 0, err
	}
	if !VerifyPassword(password, hash) {
		return 0, sql.ErrNoRows
	}
	return id, nil
}
