package users

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/CollCaz/CS348-Project/internal/audit"
	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

var (
	ErrConflict     = errors.New("user change conflicts with current state")
	errInvalidInput = errors.New("invalid user input")
	phonePattern    = regexp.MustCompile(`^\+?[0-9 ().-]+$`)
)

var roles = []string{"admin", "officer", "paramedic"}

func (in *CreateInput) normalize() bool {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Phone = strings.TrimSpace(in.Phone)
	in.Role = strings.TrimSpace(in.Role)
	return validText(in.Name, 2, 100) && validEmail(in.Email) && validPhone(in.Phone) &&
		slices.Contains(roles, in.Role)
}

func (in *UpdateInput) normalize() bool {
	if in.Name == nil && in.Email == nil && in.Phone == nil && in.IsActive == nil {
		return false
	}
	if in.Name != nil {
		*in.Name = strings.TrimSpace(*in.Name)
		if !validText(*in.Name, 2, 100) {
			return false
		}
	}
	if in.Email != nil {
		*in.Email = strings.ToLower(strings.TrimSpace(*in.Email))
		if !validEmail(*in.Email) {
			return false
		}
	}
	if in.Phone != nil {
		*in.Phone = strings.TrimSpace(*in.Phone)
		if !validPhone(*in.Phone) {
			return false
		}
	}
	return true
}

func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value && !strings.ContainsAny(value, " \t\r\n\x00")
}

func validPhone(value string) bool {
	return validText(value, 3, 20) && phonePattern.MatchString(value) && strings.ContainsAny(value, "0123456789")
}

func validText(value string, min, max int) bool {
	n := utf8.RuneCountInString(value)
	return n >= min && n <= max && !strings.ContainsRune(value, 0)
}

func createUser(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (User, error) {
	if actorID <= 0 || !in.normalize() {
		return User{}, errInvalidInput
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return User{}, errInvalidInput
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()

	user, err := insertUser(ctx, tx, User{Name: in.Name, Email: in.Email, Phone: in.Phone, Role: in.Role}, hash)
	if err != nil {
		return User{}, conflictError(err)
	}
	if err := audit.Append(ctx, tx, actorID, "user.create", "user", user.ID); err != nil {
		return User{}, err
	}
	if err := tx.Commit(); err != nil {
		return User{}, conflictError(err)
	}
	return user, nil
}

func updateUser(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (User, error) {
	if actorID <= 0 || id <= 0 || !in.normalize() {
		return User{}, errInvalidInput
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()

	var role string
	if err := tx.GetContext(ctx, &role, "SELECT role FROM users WHERE id = $1", id); err != nil {
		return User{}, err
	}
	var activeAdmins []int64
	if role == "admin" && in.IsActive != nil && !*in.IsActive {
		if err := sqlx.SelectContext(ctx, tx, &activeAdmins, `SELECT id FROM users
			WHERE role = 'admin' AND is_active ORDER BY id FOR UPDATE`); err != nil {
			return User{}, err
		}
	}

	var responderID int64
	if role == "paramedic" && in.IsActive != nil && !*in.IsActive {
		responderID, err = lockResponder(ctx, tx, id)
		if err != nil {
			return User{}, err
		}
	}

	var user User
	if err := tx.GetContext(ctx, &user, `SELECT id, name, email, phone, role, is_active
		FROM users WHERE id = $1 FOR UPDATE`, id); err != nil {
		return User{}, err
	}
	if user.Role == "admin" && user.IsActive && in.IsActive != nil && !*in.IsActive && len(activeAdmins) <= 1 {
		return User{}, ErrConflict
	}
	if user.Role == "paramedic" && responderID != 0 && in.IsActive != nil && !*in.IsActive {
		var busy bool
		if err := tx.GetContext(ctx, &busy, `SELECT EXISTS (
			SELECT 1 FROM dispatch_assignments WHERE responder_id = $1 AND status = 'active')`, responderID); err != nil {
			return User{}, err
		}
		if busy {
			return User{}, ErrConflict
		}
	}

	if in.Name != nil {
		user.Name = *in.Name
	}
	if in.Email != nil {
		user.Email = *in.Email
	}
	if in.Phone != nil {
		user.Phone = *in.Phone
	}
	if in.IsActive != nil {
		user.IsActive = *in.IsActive
	}
	_, err = tx.ExecContext(ctx, `UPDATE users SET name = $2, email = $3, phone = $4, is_active = $5 WHERE id = $1`,
		user.ID, user.Name, user.Email, user.Phone, user.IsActive)
	if err != nil {
		return User{}, conflictError(err)
	}
	if in.IsActive != nil && !*in.IsActive {
		if err := auth.RevokeSessions(ctx, tx, id); err != nil {
			return User{}, err
		}
	}
	if err := audit.Append(ctx, tx, actorID, "user.update", "user", id); err != nil {
		return User{}, err
	}
	updated, err := userByID(ctx, tx, id)
	if err != nil {
		return User{}, err
	}
	if err := tx.Commit(); err != nil {
		return User{}, conflictError(err)
	}
	return updated, nil
}

func resetPassword(ctx context.Context, db *sqlx.DB, actorID, id int64, password string) error {
	if actorID <= 0 || id <= 0 {
		return errInvalidInput
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return errInvalidInput
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, "UPDATE users SET password_hash = $2 WHERE id = $1", id, hash)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return sql.ErrNoRows
	}
	if err := auth.RevokeSessions(ctx, tx, id); err != nil {
		return err
	}
	if err := audit.Append(ctx, tx, actorID, "user.reset_password", "user", id); err != nil {
		return err
	}
	return tx.Commit()
}

func lockResponder(ctx context.Context, tx *sqlx.Tx, userID int64) (int64, error) {
	var current struct {
		AmbulanceID sql.NullInt64 `db:"ambulance_id"`
	}
	err := tx.GetContext(ctx, &current, "SELECT ambulance_id FROM responder_profiles WHERE user_id = $1", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if current.AmbulanceID.Valid {
		var ambulanceID int64
		if err := tx.GetContext(ctx, &ambulanceID, "SELECT id FROM ambulances WHERE id = $1 FOR UPDATE", current.AmbulanceID.Int64); err != nil {
			return 0, err
		}
	}
	var locked struct {
		ID          int64         `db:"id"`
		AmbulanceID sql.NullInt64 `db:"ambulance_id"`
	}
	if err := tx.GetContext(ctx, &locked, "SELECT id, ambulance_id FROM responder_profiles WHERE user_id = $1 FOR UPDATE", userID); err != nil {
		return 0, err
	}
	if current.AmbulanceID != locked.AmbulanceID {
		return 0, ErrConflict
	}
	return locked.ID, nil
}

func conflictError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return ErrConflict
	}
	return err
}

// TODO 3.4 Sanad
//   func setDuty(ctx context.Context, db *sqlx.DB, userID int64, in DutyInput) (Responder, error)
// Keep the same lock order for allocation and duty changes
// For moves lock both ambulances in ID order before the profile
// Keep allocation one to one and reject taking an allocated vehicle
// Check active dispatch_assignments for the profile and either vehicle
// If busy return 409 on reallocation, removal, deactivation or going off duty
// On duty without a vehicle still means unavailable
// Include allocation in user.update
// Audit responder.duty against entity responder and its profile ID
