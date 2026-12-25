package ambulances

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/CollCaz/CS348-Project/internal/audit"
	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

var (
	ErrConflict     = errors.New("ambulance change conflicts with current state")
	errInvalidInput = errors.New("invalid ambulance input")
	errNotOwner     = errors.New("paramedic does not own ambulance")
)

func (in *CreateInput) normalize() bool {
	in.UnitNumber = strings.TrimSpace(in.UnitNumber)
	in.PlateNumber = strings.TrimSpace(in.PlateNumber)
	if in.OperationalStatus == nil {
		status := "operational"
		in.OperationalStatus = &status
	} else {
		*in.OperationalStatus = strings.TrimSpace(*in.OperationalStatus)
	}
	return validNumber(in.UnitNumber) && validNumber(in.PlateNumber) && validStatus(*in.OperationalStatus)
}

func (in *UpdateInput) normalize() bool {
	if in.UnitNumber == nil && in.PlateNumber == nil && in.OperationalStatus == nil {
		return false
	}
	if in.UnitNumber != nil {
		*in.UnitNumber = strings.TrimSpace(*in.UnitNumber)
		if !validNumber(*in.UnitNumber) {
			return false
		}
	}
	if in.PlateNumber != nil {
		*in.PlateNumber = strings.TrimSpace(*in.PlateNumber)
		if !validNumber(*in.PlateNumber) {
			return false
		}
	}
	if in.OperationalStatus != nil {
		*in.OperationalStatus = strings.TrimSpace(*in.OperationalStatus)
		if !validStatus(*in.OperationalStatus) {
			return false
		}
	}
	return true
}

func (in *LocationInput) normalize() bool {
	return in.Latitude != nil && in.Longitude != nil &&
		!math.IsNaN(*in.Latitude) && !math.IsInf(*in.Latitude, 0) &&
		!math.IsNaN(*in.Longitude) && !math.IsInf(*in.Longitude, 0) &&
		*in.Latitude >= -90 && *in.Latitude <= 90 &&
		*in.Longitude >= -180 && *in.Longitude <= 180
}

func validNumber(value string) bool {
	n := utf8.RuneCountInString(value)
	return n >= 1 && n <= 30 && !strings.ContainsRune(value, 0)
}

func validStatus(status string) bool {
	return status == "operational" || status == "out_of_service"
}

func createAmbulance(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (Ambulance, error) {
	if actorID <= 0 || !in.normalize() {
		return Ambulance{}, errInvalidInput
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Ambulance{}, err
	}
	defer tx.Rollback()

	var id int64
	err = tx.GetContext(ctx, &id, `INSERT INTO ambulances (unit_number, plate_number, operational_status)
		VALUES ($1, $2, $3) RETURNING id`, in.UnitNumber, in.PlateNumber, *in.OperationalStatus)
	if err != nil {
		return Ambulance{}, conflictError(err)
	}
	created, err := ByID(ctx, tx, id)
	if err != nil {
		return Ambulance{}, err
	}
	if err := audit.Append(ctx, tx, actorID, "ambulance.create", "ambulance", id); err != nil {
		return Ambulance{}, err
	}
	if err := tx.Commit(); err != nil {
		return Ambulance{}, conflictError(err)
	}
	return created, nil
}

func updateAmbulance(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (Ambulance, error) {
	if actorID <= 0 || id <= 0 || !in.normalize() {
		return Ambulance{}, errInvalidInput
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Ambulance{}, err
	}
	defer tx.Rollback()

	var current struct {
		UnitNumber        string `db:"unit_number"`
		PlateNumber       string `db:"plate_number"`
		OperationalStatus string `db:"operational_status"`
	}
	if err := tx.GetContext(ctx, &current, `SELECT unit_number, plate_number, operational_status
		FROM ambulances WHERE id = $1 FOR UPDATE`, id); err != nil {
		return Ambulance{}, err
	}
	if in.OperationalStatus != nil && current.OperationalStatus == "operational" && *in.OperationalStatus == "out_of_service" {
		var busy bool
		if err := tx.GetContext(ctx, &busy, `SELECT EXISTS (
			SELECT 1 FROM dispatch_assignments WHERE ambulance_id = $1 AND status = 'active')`, id); err != nil {
			return Ambulance{}, err
		}
		if busy {
			return Ambulance{}, ErrConflict
		}
	}

	if in.UnitNumber != nil {
		current.UnitNumber = *in.UnitNumber
	}
	if in.PlateNumber != nil {
		current.PlateNumber = *in.PlateNumber
	}
	if in.OperationalStatus != nil {
		current.OperationalStatus = *in.OperationalStatus
	}
	_, err = tx.ExecContext(ctx, `UPDATE ambulances
		SET unit_number = $2, plate_number = $3, operational_status = $4 WHERE id = $1`,
		id, current.UnitNumber, current.PlateNumber, current.OperationalStatus)
	if err != nil {
		return Ambulance{}, conflictError(err)
	}
	updated, err := ByID(ctx, tx, id)
	if err != nil {
		return Ambulance{}, err
	}
	if err := audit.Append(ctx, tx, actorID, "ambulance.update", "ambulance", id); err != nil {
		return Ambulance{}, err
	}
	if err := tx.Commit(); err != nil {
		return Ambulance{}, conflictError(err)
	}
	return updated, nil
}

func updateLocation(ctx context.Context, db *sqlx.DB, actor auth.User, id int64, in LocationInput) (Ambulance, error) {
	if actor.ID <= 0 || id <= 0 || !in.normalize() || (actor.Role != "admin" && actor.Role != "paramedic") {
		return Ambulance{}, errInvalidInput
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Ambulance{}, err
	}
	defer tx.Rollback()

	var lockedID int64
	if err := tx.GetContext(ctx, &lockedID, "SELECT id FROM ambulances WHERE id = $1 FOR UPDATE", id); err != nil {
		return Ambulance{}, err
	}
	if actor.Role == "paramedic" {
		var ownerID int64
		err := tx.GetContext(ctx, &ownerID, "SELECT user_id FROM responder_profiles WHERE ambulance_id = $1 FOR UPDATE", id)
		if errors.Is(err, sql.ErrNoRows) {
			return Ambulance{}, errNotOwner
		}
		if err != nil {
			return Ambulance{}, err
		}
		if ownerID != actor.ID {
			return Ambulance{}, errNotOwner
		}
		var active bool
		err = tx.GetContext(ctx, &active, "SELECT is_active FROM users WHERE id = $1 AND role = 'paramedic' FOR UPDATE", ownerID)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && !active) {
			return Ambulance{}, errNotOwner
		}
		if err != nil {
			return Ambulance{}, err
		}
	}

	if err := saveLocation(ctx, tx, id, *in.Latitude, *in.Longitude); err != nil {
		return Ambulance{}, err
	}
	updated, err := ByID(ctx, tx, id)
	if err != nil {
		return Ambulance{}, err
	}
	if err := audit.Append(ctx, tx, actor.ID, "ambulance.location", "ambulance", id); err != nil {
		return Ambulance{}, err
	}
	if err := tx.Commit(); err != nil {
		return Ambulance{}, err
	}
	return updated, nil
}

func conflictError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		(pgErr.ConstraintName == "ambulances_unit_number_key" || pgErr.ConstraintName == "ambulances_plate_number_key") {
		return ErrConflict
	}
	return err
}
