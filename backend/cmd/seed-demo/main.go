package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/database"
	"github.com/CollCaz/CS348-Project/internal/notifications"
	"github.com/jmoiron/sqlx"
)

const demoReference = "00000000-0000-4000-8000-000000000001"

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Synthetic demo data is ready. Sample tracking reference: %s\n", demoReference)
}

func run(ctx context.Context) error {
	officerEmail := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_DEMO_OFFICER_EMAIL")))
	paramedicEmail := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_DEMO_PARAMEDIC_EMAIL")))
	officerPassword := os.Getenv("SEED_DEMO_OFFICER_PASSWORD")
	paramedicPassword := os.Getenv("SEED_DEMO_PARAMEDIC_PASSWORD")
	if !validEmail(officerEmail) || !validEmail(paramedicEmail) || officerEmail == paramedicEmail ||
		officerPassword == "" || paramedicPassword == "" {
		return errors.New("set distinct valid demo officer and paramedic emails and non-empty passwords")
	}
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return errors.New("cannot apply database migrations")
	}
	return seedDemo(ctx, db, officerEmail, officerPassword, paramedicEmail, paramedicPassword)
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

func seedDemo(ctx context.Context, db *sqlx.DB, officerEmail, officerPassword, paramedicEmail, paramedicPassword string) error {
	officerHash, err := auth.HashPassword(officerPassword)
	if err != nil {
		return errors.New("SEED_DEMO_OFFICER_PASSWORD must be 8 to 128 characters and cannot be blank")
	}
	paramedicHash, err := auth.HashPassword(paramedicPassword)
	if err != nil {
		return errors.New("SEED_DEMO_PARAMEDIC_PASSWORD must be 8 to 128 characters and cannot be blank")
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Serialize repeated seed invocations so the sample donation row stays unique.
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(438, 94)"); err != nil {
		return err
	}
	var adminID int64
	if err := tx.GetContext(ctx, &adminID, `SELECT id FROM users
		WHERE role = 'admin' AND is_active ORDER BY id LIMIT 1 FOR UPDATE`); errors.Is(err, sql.ErrNoRows) {
		return errors.New("seed an administrator before running seed-demo")
	} else if err != nil {
		return err
	}
	if _, err := seedUser(ctx, tx, "Demo Officer", officerEmail, officerPassword, officerHash, "officer"); err != nil {
		return err
	}
	paramedicID, err := seedUser(ctx, tx, "Demo Paramedic", paramedicEmail, paramedicPassword, paramedicHash, "paramedic")
	if err != nil {
		return err
	}
	ambulanceID, err := seedAmbulance(ctx, tx, "DEMO-01", "DEMO-0001", "operational", 32.8872, 13.1913)
	if err != nil {
		return err
	}
	if _, err := seedAmbulance(ctx, tx, "DEMO-02", "DEMO-0002", "out_of_service", 32.8910, 13.1810); err != nil {
		return err
	}
	if err := seedResponder(ctx, tx, paramedicID, ambulanceID); err != nil {
		return err
	}
	createdReport, reportID, err := seedReport(ctx, tx)
	if err != nil {
		return err
	}
	if createdReport {
		if err := notifications.NotifyNewReport(ctx, tx, reportID); err != nil {
			return err
		}
	}
	if err := seedDonation(ctx, tx, adminID); err != nil {
		return err
	}
	return tx.Commit()
}

func seedUser(ctx context.Context, tx *sqlx.Tx, name, email, password, hash, role string) (int64, error) {
	if _, err := tx.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ($1, $2, '000', $3, $4) ON CONFLICT (email) DO NOTHING`, name, email, hash, role); err != nil {
		return 0, err
	}
	var user struct {
		ID       int64  `db:"id"`
		Hash     string `db:"password_hash"`
		Role     string `db:"role"`
		IsActive bool   `db:"is_active"`
	}
	if err := tx.GetContext(ctx, &user, "SELECT id, password_hash, role, is_active FROM users WHERE email = $1 FOR UPDATE", email); err != nil {
		return 0, err
	}
	if user.Role != role || !user.IsActive || !auth.VerifyPassword(password, user.Hash) {
		return 0, fmt.Errorf("%s already belongs to a different or inactive account", email)
	}
	return user.ID, nil
}

func seedAmbulance(ctx context.Context, tx *sqlx.Tx, unit, plate, status string, latitude, longitude float64) (int64, error) {
	if _, err := tx.ExecContext(ctx, `INSERT INTO ambulances
		(unit_number, plate_number, operational_status, latitude, longitude, location_updated_at)
		VALUES ($1, $2, $3, $4, $5, statement_timestamp()) ON CONFLICT (unit_number) DO NOTHING`,
		unit, plate, status, latitude, longitude); err != nil {
		return 0, err
	}
	var ambulance struct {
		ID                int64   `db:"id"`
		Plate             string  `db:"plate_number"`
		Status            string  `db:"operational_status"`
		Latitude          float64 `db:"latitude"`
		Longitude         float64 `db:"longitude"`
		HasLocationUpdate bool    `db:"has_location_update"`
	}
	if err := tx.GetContext(ctx, &ambulance, `SELECT id, plate_number, operational_status, latitude, longitude,
		location_updated_at IS NOT NULL AS has_location_update FROM ambulances WHERE unit_number = $1 FOR UPDATE`, unit); err != nil {
		return 0, err
	}
	if ambulance.Plate != plate || ambulance.Status != status || ambulance.Latitude != latitude ||
		ambulance.Longitude != longitude || !ambulance.HasLocationUpdate {
		return 0, fmt.Errorf("demo ambulance %s already has different data", unit)
	}
	return ambulance.ID, nil
}

func seedResponder(ctx context.Context, tx *sqlx.Tx, userID, ambulanceID int64) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO responder_profiles (user_id, ambulance_id, duty_status)
		VALUES ($1, $2, 'on_duty') ON CONFLICT (user_id) DO NOTHING`, userID, ambulanceID); err != nil {
		return err
	}
	var responder struct {
		AmbulanceID sql.NullInt64 `db:"ambulance_id"`
		DutyStatus  string        `db:"duty_status"`
	}
	if err := tx.GetContext(ctx, &responder, "SELECT ambulance_id, duty_status FROM responder_profiles WHERE user_id = $1 FOR UPDATE", userID); err != nil {
		return err
	}
	if !responder.AmbulanceID.Valid || responder.AmbulanceID.Int64 != ambulanceID || responder.DutyStatus != "on_duty" {
		return errors.New("demo paramedic already has a different allocation or duty status")
	}
	return nil
}

func seedReport(ctx context.Context, tx *sqlx.Tx) (bool, int64, error) {
	result, err := tx.ExecContext(ctx, `INSERT INTO emergency_reports
		(reference, contact_phone, category, description, status)
		VALUES ($1, '000', 'other', 'Synthetic demonstration report; no real emergency.', 'pending')
		ON CONFLICT (reference) DO NOTHING`, demoReference)
	if err != nil {
		return false, 0, err
	}
	created, err := result.RowsAffected()
	if err != nil {
		return false, 0, err
	}
	var reportID int64
	if err := tx.GetContext(ctx, &reportID, "SELECT id FROM emergency_reports WHERE reference = $1 FOR UPDATE", demoReference); err != nil {
		return false, 0, err
	}
	if created == 1 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO report_locations (report_id, latitude, longitude, source)
			VALUES ($1, 32.8900, 13.1800, 'manual')`, reportID); err != nil {
			return false, 0, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO status_history (report_id, status, changed_by)
			VALUES ($1, 'pending', NULL)`, reportID); err != nil {
			return false, 0, err
		}
	}
	return created == 1, reportID, nil
}

func seedDonation(ctx context.Context, tx *sqlx.Tx, adminID int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO blood_donation_requests
		(blood_group, hospital, contact_phone, description, created_by)
		SELECT 'O+', 'Demo General Hospital', '000', 'Synthetic demonstration request; do not contact.', $1
		WHERE NOT EXISTS (SELECT 1 FROM blood_donation_requests WHERE created_by = $1
			AND blood_group = 'O+' AND hospital = 'Demo General Hospital' AND contact_phone = '000'
			AND description = 'Synthetic demonstration request; do not contact.')`, adminID)
	return err
}
