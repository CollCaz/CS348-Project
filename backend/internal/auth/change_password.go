package auth

import (
	"context"
	"errors"

	"github.com/CollCaz/CS348-Project/internal/audit"
	"github.com/jmoiron/sqlx"
)

var errCurrentPassword = errors.New("incorrect current password")

func changePassword(ctx context.Context, db *sqlx.DB, userID int64, current, replacement string) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var hash string
	err = tx.GetContext(ctx, &hash, "SELECT password_hash FROM users WHERE id = $1 AND is_active FOR UPDATE", userID)
	if err != nil {
		return err
	}
	if !VerifyPassword(current, hash) {
		return errCurrentPassword
	}

	newHash, err := HashPassword(replacement)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET password_hash = $1 WHERE id = $2", newHash, userID); err != nil {
		return err
	}
	if err := RevokeSessions(ctx, tx, userID); err != nil {
		return err
	}
	if err := audit.Append(ctx, tx, userID, "user.change_password", "user", userID); err != nil {
		return err
	}
	return tx.Commit()
}
