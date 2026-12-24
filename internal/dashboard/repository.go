package dashboard

// TODO 8.1 Sanad
//   func countReports(ctx context.Context, q sqlx.ExtContext) (ReportCounts, error)
//
// Use simple aggregates in PostgreSQL without storing totals
// Count each report once by its current emergency_reports.status
// Ignore status_history and return zero for any status with no reports

// TODO 8.2 Sanad
//   func countFleet(ctx context.Context, q sqlx.ExtContext) (FleetCounts, error)
//
// Count all ambulances including unallocated ones and split by operational_status
// Count only active rows in dispatch_assignments for active_assignments
// Keep assignment history from inflating vehicle counts
//
// For available reuse your 3.6 function with the same q
//   ambulances.CountAvailable(ctx context.Context, q sqlx.ExtContext) (int, error)
// Keep the eligibility rules in ambulances so dispatch and the dashboard agree
