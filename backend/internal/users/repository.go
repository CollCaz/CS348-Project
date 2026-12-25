package users

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type userRow struct {
	ID          int64          `db:"id"`
	Name        string         `db:"name"`
	Email       string         `db:"email"`
	Phone       string         `db:"phone"`
	Role        string         `db:"role"`
	IsActive    bool           `db:"is_active"`
	ResponderID sql.NullInt64  `db:"responder_id"`
	DutyStatus  sql.NullString `db:"duty_status"`
	AmbulanceID sql.NullInt64  `db:"ambulance_id"`
	UnitNumber  sql.NullString `db:"unit_number"`
}

const userSelect = `SELECT u.id, u.name, u.email, u.phone, u.role, u.is_active,
	p.id AS responder_id, p.duty_status, a.id AS ambulance_id, a.unit_number
	FROM users u
	LEFT JOIN responder_profiles p ON p.user_id = u.id AND u.role = 'paramedic'
	LEFT JOIN ambulances a ON a.id = p.ambulance_id`

func listUsers(ctx context.Context, q sqlx.ExtContext, role string, active *bool, page, limit int) ([]User, int, error) {
	var activeValue any
	if active != nil {
		activeValue = *active
	}
	const filter = ` WHERE ($1::text = '' OR u.role = $1)
		AND ($2::boolean IS NULL OR u.is_active = $2)`
	args := []any{role, activeValue}
	var total int
	if err := sqlx.GetContext(ctx, q, &total, "SELECT count(*) FROM users u"+filter, args...); err != nil {
		return nil, 0, err
	}

	rows := []userRow{}
	err := sqlx.SelectContext(ctx, q, &rows, userSelect+filter+
		" ORDER BY u.id LIMIT $3 OFFSET $4", append(args, limit, (page-1)*limit)...)
	if err != nil {
		return nil, 0, err
	}
	users := make([]User, len(rows))
	for i, row := range rows {
		users[i] = row.user()
	}
	return users, total, nil
}

func insertUser(ctx context.Context, tx *sqlx.Tx, user User, hash string) (User, error) {
	err := tx.GetContext(ctx, &user.ID, `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		user.Name, user.Email, user.Phone, hash, user.Role)
	if err != nil {
		return User{}, err
	}
	user.IsActive = true
	if user.Role == "paramedic" {
		var responder Responder
		err = tx.GetContext(ctx, &responder.ID, `INSERT INTO responder_profiles (user_id)
			VALUES ($1) RETURNING id`, user.ID)
		if err != nil {
			return User{}, err
		}
		responder.DutyStatus = "off_duty"
		user.Responder = &responder
	}
	return user, nil
}

func userByID(ctx context.Context, q sqlx.ExtContext, id int64) (User, error) {
	var row userRow
	if err := sqlx.GetContext(ctx, q, &row, userSelect+" WHERE u.id = $1", id); err != nil {
		return User{}, err
	}
	return row.user(), nil
}

func (row userRow) user() User {
	user := User{ID: row.ID, Name: row.Name, Email: row.Email, Phone: row.Phone, Role: row.Role, IsActive: row.IsActive}
	if row.ResponderID.Valid {
		responder := &Responder{ID: row.ResponderID.Int64, DutyStatus: row.DutyStatus.String}
		if row.AmbulanceID.Valid {
			responder.Ambulance = &Ambulance{ID: row.AmbulanceID.Int64, UnitNumber: row.UnitNumber.String}
		}
		user.Responder = responder
	}
	return user
}

// TODO 3.4 Sanad
//   func ResponderForUser(ctx context.Context, q sqlx.ExtContext, userID int64) (Responder, error)
// Find responder_profiles by user_id and include the allocated ambulance
// Return sql.ErrNoRows for a missing profile
// Keep every user when joining profiles and ambulances for the staff list
// Use profile IDs for dispatch_assignments.responder_id and user IDs for sessions
// Change ambulance_id and duty_status on the profile without touching history
