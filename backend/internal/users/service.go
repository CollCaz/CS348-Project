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
	"github.com/CollCaz/CS348-Project/internal/httpx"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

var (
	ErrConflict          = errors.New("user change conflicts with current state")
	errInvalidInput      = errors.New("invalid user input")
	errAmbulanceNotFound = errors.New("ambulance not found")
	phonePattern         = regexp.MustCompile(`^\+?[0-9 ().-]+$`)
)

var roles = []string{"admin", "officer", "paramedic"}

func (in *CreateInput) normalize() httpx.FieldErrors {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Phone = strings.TrimSpace(in.Phone)
	in.Role = strings.TrimSpace(in.Role)
	var fields httpx.FieldErrors
	fields.Check(validText(in.Name, 2, 100), "name", "Use 2 to 100 characters")
	fields.Check(validEmail(in.Email), "email", "Use a valid email address")
	fields.Check(validPhone(in.Phone), "phone", "Use 3 to 20 characters with digits and ordinary phone separators")
	fields.Check(slices.Contains(roles, in.Role), "role", "Choose a listed role")
	return fields
}

func (in *UpdateInput) normalize() httpx.FieldErrors {
	var fields httpx.FieldErrors
	fields.Check(in.Name != nil || in.Email != nil || in.Phone != nil || in.IsActive != nil ||
		in.ambulanceIDSet || in.AmbulanceID != nil, "body", "Provide at least one field")
	if in.AmbulanceID != nil {
		in.ambulanceIDSet = true
		fields.Check(*in.AmbulanceID > 0, "ambulance_id", "Choose a listed ambulance")
	}
	if in.Name != nil {
		*in.Name = strings.TrimSpace(*in.Name)
		fields.Check(validText(*in.Name, 2, 100), "name", "Use 2 to 100 characters")
	}
	if in.Email != nil {
		*in.Email = strings.ToLower(strings.TrimSpace(*in.Email))
		fields.Check(validEmail(*in.Email), "email", "Use a valid email address")
	}
	if in.Phone != nil {
		*in.Phone = strings.TrimSpace(*in.Phone)
		fields.Check(validPhone(*in.Phone), "phone", "Use 3 to 20 characters with digits and ordinary phone separators")
	}
	return fields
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
	if actorID <= 0 {
		return User{}, errInvalidInput
	}
	if fields := in.normalize(); len(fields) > 0 {
		return User{}, httpx.InvalidFields(errInvalidInput, fields)
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return User{}, httpx.InvalidFields(errInvalidInput, httpx.FieldErrors{"password": "Use 8 to 128 characters that are not all spaces"})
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
	if actorID <= 0 || id <= 0 {
		return User{}, errInvalidInput
	}
	if fields := in.normalize(); len(fields) > 0 {
		return User{}, httpx.InvalidFields(errInvalidInput, fields)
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
	if in.ambulanceIDSet && role != "paramedic" {
		return User{}, errInvalidInput
	}
	var activeAdmins []int64
	if role == "admin" && in.IsActive != nil && !*in.IsActive {
		if err := sqlx.SelectContext(ctx, tx, &activeAdmins, `SELECT id FROM users
			WHERE role = 'admin' AND is_active ORDER BY id FOR UPDATE`); err != nil {
			return User{}, err
		}
	}

	var responder *responderState
	disabling := in.IsActive != nil && !*in.IsActive
	if role == "paramedic" && (disabling || in.ambulanceIDSet) {
		locked, err := lockResponder(ctx, tx, id, in.AmbulanceID, in.ambulanceIDSet)
		if err != nil {
			return User{}, err
		}
		responder = &locked
	}

	var user User
	if err := tx.GetContext(ctx, &user, `SELECT id, name, email, phone, role, is_active
		FROM users WHERE id = $1 FOR UPDATE`, id); err != nil {
		return User{}, err
	}
	if user.Role == "admin" && user.IsActive && in.IsActive != nil && !*in.IsActive && len(activeAdmins) <= 1 {
		return User{}, ErrConflict
	}
	allocationChanged := responder != nil && in.ambulanceIDSet && !sameAmbulance(responder.AmbulanceID, in.AmbulanceID)
	if responder != nil && (disabling || allocationChanged) {
		busy, err := hasActiveAssignment(ctx, tx, responder.ID, responder.AmbulanceID, in.AmbulanceID)
		if err != nil {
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
	if allocationChanged {
		if _, err := tx.ExecContext(ctx, "UPDATE responder_profiles SET ambulance_id = $2 WHERE id = $1", responder.ID, in.AmbulanceID); err != nil {
			return User{}, conflictError(err)
		}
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
		return httpx.InvalidFields(errInvalidInput, httpx.FieldErrors{"new_password": "Use 8 to 128 characters that are not all spaces"})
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

type responderState struct {
	ID          int64
	AmbulanceID *int64
}

func lockResponder(ctx context.Context, tx *sqlx.Tx, userID int64, requested *int64, allocationSet bool) (responderState, error) {
	var current struct {
		ID          int64         `db:"id"`
		AmbulanceID sql.NullInt64 `db:"ambulance_id"`
	}
	err := tx.GetContext(ctx, &current, "SELECT id, ambulance_id FROM responder_profiles WHERE user_id = $1", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return responderState{}, ErrConflict
	}
	if err != nil {
		return responderState{}, err
	}
	ambulanceIDs := make([]int64, 0, 2)
	if current.AmbulanceID.Valid {
		ambulanceIDs = append(ambulanceIDs, current.AmbulanceID.Int64)
	}
	if allocationSet && requested != nil {
		ambulanceIDs = append(ambulanceIDs, *requested)
	}
	slices.Sort(ambulanceIDs)
	ambulanceIDs = slices.Compact(ambulanceIDs)
	for _, ambulanceID := range ambulanceIDs {
		var lockedID int64
		if err := tx.GetContext(ctx, &lockedID, "SELECT id FROM ambulances WHERE id = $1 FOR UPDATE", ambulanceID); err != nil {
			if errors.Is(err, sql.ErrNoRows) && allocationSet && requested != nil && *requested == ambulanceID {
				return responderState{}, errAmbulanceNotFound
			}
			return responderState{}, err
		}
	}
	var locked struct {
		ID          int64         `db:"id"`
		AmbulanceID sql.NullInt64 `db:"ambulance_id"`
	}
	if err := tx.GetContext(ctx, &locked, "SELECT id, ambulance_id FROM responder_profiles WHERE user_id = $1 FOR UPDATE", userID); err != nil {
		return responderState{}, err
	}
	if current.ID != locked.ID || current.AmbulanceID != locked.AmbulanceID {
		return responderState{}, ErrConflict
	}
	state := responderState{ID: locked.ID}
	if locked.AmbulanceID.Valid {
		state.AmbulanceID = &locked.AmbulanceID.Int64
	}
	return state, nil
}

func sameAmbulance(current, requested *int64) bool {
	if current == nil || requested == nil {
		return current == nil && requested == nil
	}
	return *current == *requested
}

func hasActiveAssignment(ctx context.Context, tx *sqlx.Tx, responderID int64, current, requested *int64) (bool, error) {
	var busy bool
	err := tx.GetContext(ctx, &busy, `SELECT EXISTS (
		SELECT 1 FROM dispatch_assignments
		WHERE status = 'active' AND (responder_id = $1 OR ambulance_id = $2 OR ambulance_id = $3))`,
		responderID, idOrZero(current), idOrZero(requested))
	return busy, err
}

func idOrZero(id *int64) int64 {
	if id == nil {
		return 0
	}
	return *id
}

func setDuty(ctx context.Context, db *sqlx.DB, userID int64, in DutyInput) (Responder, error) {
	in.DutyStatus = strings.TrimSpace(in.DutyStatus)
	if userID <= 0 || (in.DutyStatus != "on_duty" && in.DutyStatus != "off_duty") {
		return Responder{}, errInvalidInput
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Responder{}, err
	}
	defer tx.Rollback()

	var role string
	if err := tx.GetContext(ctx, &role, "SELECT role FROM users WHERE id = $1", userID); err != nil {
		return Responder{}, err
	}
	if role != "paramedic" {
		return Responder{}, errInvalidInput
	}
	responder, err := lockResponder(ctx, tx, userID, nil, false)
	if err != nil {
		return Responder{}, err
	}
	var active bool
	if err := tx.GetContext(ctx, &active, "SELECT is_active FROM users WHERE id = $1 FOR UPDATE", userID); err != nil {
		return Responder{}, err
	}
	if !active {
		return Responder{}, ErrConflict
	}
	if in.DutyStatus == "off_duty" {
		busy, err := hasActiveAssignment(ctx, tx, responder.ID, responder.AmbulanceID, nil)
		if err != nil {
			return Responder{}, err
		}
		if busy {
			return Responder{}, ErrConflict
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE responder_profiles SET duty_status = $2 WHERE id = $1", responder.ID, in.DutyStatus); err != nil {
		return Responder{}, err
	}
	if err := audit.Append(ctx, tx, userID, "responder.duty", "responder", responder.ID); err != nil {
		return Responder{}, err
	}
	updated, err := ResponderForUser(ctx, tx, userID)
	if err != nil {
		return Responder{}, err
	}
	if err := tx.Commit(); err != nil {
		return Responder{}, err
	}
	return updated, nil
}

func conflictError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key", "responder_profiles_ambulance_id_key":
			return ErrConflict
		}
	}
	return err
}
