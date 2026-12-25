//go:build integration

package dispatch

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/auth"
	"github.com/CollCaz/CS348-Project/internal/reports"
	"github.com/CollCaz/CS348-Project/internal/routing"
	"github.com/CollCaz/CS348-Project/internal/testutil"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

type routeStub struct {
	result routing.Route
	err    error
}

func (s routeStub) Durations(context.Context, []routing.Point, routing.Point) ([]float64, error) {
	return nil, errors.New("unused")
}

func (s routeStub) Route(context.Context, routing.Point, routing.Point) (routing.Route, error) {
	return s.result, s.err
}

type dispatchFixture struct {
	db          *sqlx.DB
	officerID   int64
	medicID     int64
	responderID int64
	reportID    int64
	ambulanceID int64
}

func newDispatchFixture(t *testing.T) dispatchFixture {
	t.Helper()
	db := testutil.NewDB(t)
	ctx := t.Context()
	var f dispatchFixture
	f.db = db
	require.NoError(t, db.GetContext(ctx, &f.officerID, `INSERT INTO users
		(name,email,phone,password_hash,role) VALUES ('Officer','officer@example.org','111','unused','officer') RETURNING id`))
	require.NoError(t, db.GetContext(ctx, &f.medicID, `INSERT INTO users
		(name,email,phone,password_hash,role) VALUES ('Medic','medic@example.org','222','unused','paramedic') RETURNING id`))
	require.NoError(t, db.GetContext(ctx, &f.ambulanceID, `INSERT INTO ambulances
		(unit_number,plate_number,operational_status,latitude,longitude,location_updated_at)
		VALUES ('001','SYN-1','operational',32.9,13.2,statement_timestamp()) RETURNING id`))
	require.NoError(t, db.GetContext(ctx, &f.responderID, `INSERT INTO responder_profiles (user_id,ambulance_id,duty_status)
		VALUES ($1,$2,'on_duty') RETURNING id`, f.medicID, f.ambulanceID))
	f.reportID = insertReviewedReport(t, db)
	return f
}

func insertReviewedReport(t *testing.T, db *sqlx.DB) int64 {
	t.Helper()
	ctx := t.Context()
	var id int64
	require.NoError(t, db.GetContext(ctx, &id, `INSERT INTO emergency_reports
		(reference,contact_phone,category,description,priority,status,reviewed_by,reviewed_at)
		VALUES (gen_random_uuid(),'555-0100','injury','Synthetic incident','high','reviewed',1,statement_timestamp()) RETURNING id`))
	_, err := db.ExecContext(ctx, `INSERT INTO report_locations (report_id,latitude,longitude,source)
		VALUES ($1,32.8,13.1,'manual')`, id)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO status_history (report_id,status,changed_by) VALUES ($1,'pending',NULL),($1,'reviewed',1)`, id)
	require.NoError(t, err)
	return id
}

func TestAssignProgressListAndRoute(t *testing.T) {
	f := newDispatchFixture(t)
	ctx := t.Context()
	created, err := assign(ctx, f.db, f.officerID, f.reportID, f.ambulanceID)
	require.NoError(t, err)
	require.Equal(t, "active", created.Status)
	require.Equal(t, "assigned", created.ReportStatus)
	require.Equal(t, f.responderID, created.ResponderID)

	medic := auth.User{ID: f.medicID, Role: "paramedic"}
	items, total, err := listAssignments(ctx, f.db, medic, assignmentFilters{}, 1, 20)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, items, 1)
	_, total, err = listAssignments(ctx, f.db, auth.User{ID: f.officerID, Role: "officer"}, assignmentFilters{}, 1, 20)
	require.NoError(t, err)
	require.Equal(t, 1, total)

	provider := routeStub{result: routing.Route{
		Coordinates:    [][2]float64{{13.2, 32.9}, {13.1, 32.8}},
		DistanceMeters: floatPointer(1200), DurationSeconds: floatPointer(240),
	}}
	routeResult, err := route(ctx, f.db, medic, created.ID, provider)
	require.NoError(t, err)
	require.True(t, routeResult.Available)
	require.Equal(t, routing.Point{Latitude: 32.9, Longitude: 13.2}, routeResult.Origin)
	require.False(t, routeResult.OriginUpdatedAt.IsZero())
	require.Equal(t, "LineString", routeResult.Geometry.Type)
	_, err = route(ctx, f.db, auth.User{ID: 999, Role: "paramedic"}, created.ID, provider)
	require.ErrorIs(t, err, sql.ErrNoRows)
	withoutProvider, err := route(ctx, f.db, medic, created.ID, nil)
	require.NoError(t, err)
	require.False(t, withoutProvider.Available)
	require.Nil(t, withoutProvider.Geometry)
	require.Equal(t, "route_unavailable", withoutProvider.Reason)

	for _, status := range []string{"en_route", "arrived", "completed"} {
		updated, err := progress(ctx, f.db, medic, created.ID, status)
		require.NoError(t, err)
		require.Equal(t, status, updated.ReportStatus)
	}
	require.Equal(t, "completed", assignmentByIDMust(t, f.db, created.ID).Status)
	var history int
	require.NoError(t, f.db.GetContext(ctx, &history, "SELECT count(*) FROM status_history WHERE report_id = $1", f.reportID))
	require.Equal(t, 6, history)
}

func TestCancelAssignmentReleasesVehicleAndNotifies(t *testing.T) {
	f := newDispatchFixture(t)
	ctx := t.Context()
	created, err := assign(ctx, f.db, f.officerID, f.reportID, f.ambulanceID)
	require.NoError(t, err)
	cancelled, err := cancelAssignment(ctx, f.db, f.officerID, created.ID)
	require.NoError(t, err)
	require.Equal(t, "cancelled", cancelled.Status)
	require.Equal(t, "reviewed", cancelled.ReportStatus)
	reattempt, err := assign(ctx, f.db, f.officerID, f.reportID, f.ambulanceID)
	require.NoError(t, err)
	require.NotEqual(t, created.ID, reattempt.ID)
	var messages int
	require.NoError(t, f.db.GetContext(ctx, &messages, `SELECT count(*) FROM notifications WHERE user_id = $1`, f.medicID))
	require.Equal(t, 3, messages)
	_, err = cancelAssignment(ctx, f.db, f.officerID, created.ID)
	require.ErrorIs(t, err, ErrConflict)
}

func TestCancelAssignedReportEndsAssignment(t *testing.T) {
	f := newDispatchFixture(t)
	ctx := t.Context()
	created, err := assign(ctx, f.db, f.officerID, f.reportID, f.ambulanceID)
	require.NoError(t, err)
	cancelled := cancelReportAsOfficer(f.db, f.officerID, f.reportID)
	require.Equal(t, http.StatusOK, cancelled.Code)
	var status struct {
		Status string `json:"status"`
	}
	require.NoError(t, json.Unmarshal(cancelled.Body.Bytes(), &status))
	require.Equal(t, "cancelled", status.Status)
	require.Equal(t, "cancelled", assignmentByIDMust(t, f.db, created.ID).Status)
	var messages int
	require.NoError(t, f.db.GetContext(ctx, &messages, "SELECT count(*) FROM notifications WHERE user_id = $1", f.medicID))
	require.Equal(t, 2, messages)
}

func TestCancelReportAfterDepartureIsBlocked(t *testing.T) {
	f := newDispatchFixture(t)
	ctx := t.Context()
	created, err := assign(ctx, f.db, f.officerID, f.reportID, f.ambulanceID)
	require.NoError(t, err)
	medic := auth.User{ID: f.medicID, Role: "paramedic"}
	_, err = progress(ctx, f.db, medic, created.ID, "en_route")
	require.NoError(t, err)
	response := cancelReportAsOfficer(f.db, f.officerID, f.reportID)
	require.Equal(t, http.StatusConflict, response.Code)
	require.Equal(t, "active", assignmentByIDMust(t, f.db, created.ID).Status)
}

func cancelReportAsOfficer(db *sqlx.DB, officerID, reportID int64) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/reports/"+strconv.FormatInt(reportID, 10)+"/cancel", nil)
	req.SetPathValue("id", strconv.FormatInt(reportID, 10))
	req = req.WithContext(auth.WithUser(req.Context(), auth.User{ID: officerID, Role: "officer"}))
	recorder := httptest.NewRecorder()
	(reports.Handler{DB: db}).Cancel(recorder, req)
	return recorder
}

func TestAssignmentRechecksEligibilityAndConcurrentSelection(t *testing.T) {
	f := newDispatchFixture(t)
	ctx := t.Context()
	_, err := f.db.ExecContext(ctx, "UPDATE ambulances SET operational_status = 'out_of_service' WHERE id = $1", f.ambulanceID)
	require.NoError(t, err)
	_, err = assign(ctx, f.db, f.officerID, f.reportID, f.ambulanceID)
	require.ErrorIs(t, err, ErrConflict)
	_, err = f.db.ExecContext(ctx, "UPDATE ambulances SET operational_status = 'operational' WHERE id = $1", f.ambulanceID)
	require.NoError(t, err)

	secondReport := insertReviewedReport(t, f.db)
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, reportID := range []int64{f.reportID, secondReport} {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			<-start
			_, err := assign(ctx, f.db, f.officerID, id, f.ambulanceID)
			errs <- err
		}(reportID)
	}
	close(start)
	wg.Wait()
	close(errs)
	succeeded, conflicted := 0, 0
	for err := range errs {
		if err == nil {
			succeeded++
		} else if errors.Is(err, ErrConflict) {
			conflicted++
		} else {
			t.Fatalf("unexpected assignment error: %v", err)
		}
	}
	require.Equal(t, 1, succeeded)
	require.Equal(t, 1, conflicted)
}

func TestRankReportCandidatesUsesEligibleVehicles(t *testing.T) {
	f := newDispatchFixture(t)
	ctx := t.Context()

	var secondMedicID, secondAmbulanceID int64
	require.NoError(t, f.db.GetContext(ctx, &secondMedicID, `INSERT INTO users
		(name,email,phone,password_hash,role) VALUES ('Closer','closer@example.org','333','unused','paramedic') RETURNING id`))
	require.NoError(t, f.db.GetContext(ctx, &secondAmbulanceID, `INSERT INTO ambulances
		(unit_number,plate_number,operational_status,latitude,longitude,location_updated_at)
		VALUES ('002','SYN-2','operational',32.81,13.11,statement_timestamp()) RETURNING id`))
	var secondResponderID int64
	require.NoError(t, f.db.GetContext(ctx, &secondResponderID, `INSERT INTO responder_profiles (user_id,ambulance_id,duty_status)
		VALUES ($1,$2,'on_duty') RETURNING id`, secondMedicID, secondAmbulanceID))

	var unavailableAmbulanceID int64
	require.NoError(t, f.db.GetContext(ctx, &unavailableAmbulanceID, `INSERT INTO ambulances
		(unit_number,plate_number,operational_status,latitude,longitude,location_updated_at)
		VALUES ('003','SYN-3','operational',32.8,13.1,statement_timestamp()) RETURNING id`))
	var unavailableMedicID int64
	require.NoError(t, f.db.GetContext(ctx, &unavailableMedicID, `INSERT INTO users
		(name,email,phone,password_hash,role) VALUES ('Off duty','off@example.org','444','unused','paramedic') RETURNING id`))
	_, err := f.db.ExecContext(ctx, `INSERT INTO responder_profiles (user_id,ambulance_id,duty_status)
		VALUES ($1,$2,'off_duty')`, unavailableMedicID, unavailableAmbulanceID)
	require.NoError(t, err)

	provider := &durationStub{values: []float64{240, 90}}
	got, err := rankReportCandidates(ctx, f.db, f.reportID, provider)
	require.NoError(t, err)
	require.Equal(t, rankingTravelTime, got.RankingMethod)
	require.Len(t, got.Candidates, 2)
	require.Equal(t, secondAmbulanceID, got.Candidates[0].AmbulanceID)
	require.Equal(t, secondResponderID, got.Candidates[0].ResponderID)
	require.Equal(t, float64(90), *got.Candidates[0].EstimatedDurationSeconds)
	require.Equal(t, 1, provider.calls)

	_, err = f.db.ExecContext(ctx, "UPDATE emergency_reports SET status = 'assigned' WHERE id = $1", f.reportID)
	require.NoError(t, err)
	_, err = rankReportCandidates(ctx, f.db, f.reportID, nil)
	require.ErrorIs(t, err, ErrConflict)
}

func assignmentByIDMust(t *testing.T, db *sqlx.DB, id int64) Assignment {
	t.Helper()
	a, err := assignmentByID(t.Context(), db, id)
	require.NoError(t, err)
	return a
}

func floatPointer(value float64) *float64 { return &value }
