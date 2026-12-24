package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

const sessionSecretSize = 32

type User struct {
	ID   int64
	Role string
}

func sessionHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// The caller commits the login transaction before sending the token.
func createSession(ctx context.Context, tx *sqlx.Tx, userID int64, ttl time.Duration) (string, time.Time, error) {
	if ttl <= 0 {
		return "", time.Time{}, errors.New("session lifetime must be positive")
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= now()"); err != nil {
		return "", time.Time{}, err
	}

	var secret [sessionSecretSize]byte
	rand.Read(secret[:])
	token := hex.EncodeToString(secret[:])
	var expires time.Time
	err := tx.GetContext(ctx, &expires, `INSERT INTO sessions (token_hash, user_id, expires_at)
		SELECT $1, id, now() + $3 * interval '1 second'
		FROM users WHERE id = $2 AND is_active
		RETURNING expires_at`, sessionHash(token), userID, ttl.Seconds())
	if err != nil {
		return "", time.Time{}, err
	}
	return token, expires, nil
}

// SessionUser returns sql.ErrNoRows for unknown, expired or disabled sessions.
func SessionUser(ctx context.Context, db *sqlx.DB, token string) (User, error) {
	if len(token) != hex.EncodedLen(sessionSecretSize) {
		return User{}, sql.ErrNoRows
	}
	var user User
	err := db.GetContext(ctx, &user, `SELECT u.id, u.role
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.is_active`, sessionHash(token))
	return user, err
}

func deleteSession(ctx context.Context, db *sqlx.DB, token string) error {
	_, err := db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = $1", sessionHash(token))
	return err
}

// RevokeSessions runs in the same transaction as the account or password change.
func RevokeSessions(ctx context.Context, tx *sqlx.Tx, userID int64) error {
	_, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = $1", userID)
	return err
}
