//go:build integration

package main

import (
	"context"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/testutil"
)

func TestSeedDemoIsIdempotent(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := context.Background()
	adminHash, err := auth.HashPassword("synthetic-admin-password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ('Demo Admin', 'admin@example.test', '000', $1, 'admin')`, adminHash); err != nil {
		t.Fatal(err)
	}

	if err := seedDemo(ctx, db, "officer@example.test", "synthetic-officer-password", "paramedic@example.test", "synthetic-paramedic-password"); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	if err := seedDemo(ctx, db, "officer@example.test", "synthetic-officer-password", "paramedic@example.test", "synthetic-paramedic-password"); err != nil {
		t.Fatalf("repeat seed: %v", err)
	}

	checks := []struct {
		name  string
		query string
		want  int
	}{
		{"officer", "SELECT count(*) FROM users WHERE email = 'officer@example.test' AND role = 'officer'", 1},
		{"paramedic", "SELECT count(*) FROM users WHERE email = 'paramedic@example.test' AND role = 'paramedic'", 1},
		{"ambulances", "SELECT count(*) FROM ambulances WHERE unit_number IN ('DEMO-01', 'DEMO-02')", 2},
		{"responder allocation", `SELECT count(*) FROM responder_profiles p JOIN users u ON u.id = p.user_id
			JOIN ambulances a ON a.id = p.ambulance_id WHERE u.email = 'paramedic@example.test'
			AND a.unit_number = 'DEMO-01' AND p.duty_status = 'on_duty'`, 1},
		{"sample report", "SELECT count(*) FROM emergency_reports WHERE reference = '" + demoReference + "'", 1},
		{"sample report history", `SELECT count(*) FROM status_history h JOIN emergency_reports r ON r.id = h.report_id
			WHERE r.reference = '` + demoReference + `' AND h.status = 'pending'`, 1},
		{"sample donation", `SELECT count(*) FROM blood_donation_requests WHERE hospital = 'Demo General Hospital'
			AND description = 'Synthetic demonstration request; do not contact.'`, 1},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			var got int
			if err := db.GetContext(ctx, &got, check.query); err != nil {
				t.Fatal(err)
			}
			if got != check.want {
				t.Fatalf("count = %d, want %d", got, check.want)
			}
		})
	}

	if err := seedDemo(ctx, db, "officer@example.test", "different-officer-password", "paramedic@example.test", "synthetic-paramedic-password"); err == nil {
		t.Fatal("changed credentials unexpectedly succeeded")
	}
	var reportCount int
	if err := db.GetContext(ctx, &reportCount, "SELECT count(*) FROM emergency_reports WHERE reference = $1", demoReference); err != nil {
		t.Fatal(err)
	}
	if reportCount != 1 {
		t.Fatalf("failed seed changed report count to %d", reportCount)
	}
}
