package dashboard

import (
	"context"

	"github.com/CollCaz/CS348-Project/internal/ambulances"
	"github.com/jmoiron/sqlx"
)

func countReports(ctx context.Context, q sqlx.ExtContext) (ReportCounts, error) {
	var counts ReportCounts
	err := sqlx.GetContext(ctx, q, &counts, `SELECT
			count(*) FILTER (WHERE status = 'pending') AS pending,
			count(*) FILTER (WHERE status = 'reviewed') AS reviewed,
			count(*) FILTER (WHERE status = 'assigned') AS assigned,
			count(*) FILTER (WHERE status = 'en_route') AS en_route,
			count(*) FILTER (WHERE status = 'arrived') AS arrived,
			count(*) FILTER (WHERE status = 'completed') AS completed,
			count(*) FILTER (WHERE status = 'cancelled') AS cancelled
		FROM emergency_reports`)
	return counts, err
}

func countFleet(ctx context.Context, q sqlx.ExtContext) (FleetCounts, error) {
	var counts FleetCounts
	err := sqlx.GetContext(ctx, q, &counts, `SELECT count(*) AS total,
			count(*) FILTER (WHERE operational_status = 'operational') AS operational,
			count(*) FILTER (WHERE operational_status = 'out_of_service') AS out_of_service,
			(SELECT count(*) FROM dispatch_assignments WHERE status = 'active') AS active_assignments
		FROM ambulances`)
	if err != nil {
		return FleetCounts{}, err
	}
	counts.Available, err = ambulances.CountAvailable(ctx, q)
	return counts, err
}
