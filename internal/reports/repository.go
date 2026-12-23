package reports

// TODO 4.1 Amjad
// Use parameterized queries and explicit columns from migrations/00001_initial_schema.sql
//
//   func insertReport(ctx context.Context, tx *sqlx.Tx, reference string, in SubmitInput) (int64, Receipt, error)
//   func AppendHistory(ctx context.Context, tx *sqlx.Tx, reportID int64, status string, changedBy *int64) error
//
// Insert the pending emergency_reports row with no priority or review fields
// Use its ID for one report_locations row and return the ID and Receipt
// AppendHistory adds one status_history row and accepts nil for anonymous submission
// Always use the caller's tx for writes and leave commit and rollback to the caller

// TODO 4.2 Amjad
//
//   func track(ctx context.Context, q sqlx.ExtContext, reference string) (Tracking, error)
//
// Look up emergency_reports by reference and select only the four public fields
// Preserve sql.ErrNoRows for missing records in all single record lookups

// TODO 4.3 Amjad
//
//   func listReports(ctx context.Context, q sqlx.ExtContext, filters Filters, page, limit int) ([]Summary, int, error)
//   func reportDetail(ctx context.Context, q sqlx.ExtContext, id int64, actor auth.User) (Detail, error)
//
// Apply the same filters to the rows and the total before pagination
// For pending show oldest first
// For reviewed show critical then high then medium then low with oldest first within each priority
// For other or mixed statuses show newest first
// Use created_at for age and break ties by ID on every page
//
// Officers and admins can read any report including one without an assignment
// For a paramedic restrict the detail query to an active dispatch_assignments row
// Match its report_id to this report and responder_id to responder_profiles.id
// That profile's user_id must equal actor.ID from the session
// A past assignment or current vehicle allocation alone gives no access
// Only load history after checking access and order it by created_at then id

// TODO 4.4 Amjad
//
//   func LockReport(ctx context.Context, tx *sqlx.Tx, id int64) (Summary, error)
//   func saveReview(ctx context.Context, tx *sqlx.Tx, officerID, id int64, in ReviewInput) (Summary, error)
//
// LockReport reads the report with FOR UPDATE so we can check its current status
// In saveReview set status to reviewed and update category, priority and updated_at
// Set reviewed_by and reviewed_at in that same write
// Use database time and return the updated Summary

// TODO 4.5 Amjad
//
//   func SetStatus(ctx context.Context, tx *sqlx.Tx, id int64, status string, actorID int64) (Summary, error)
//
// The caller locks the report and checks the transition first
// Update status and updated_at and call AppendHistory once in the same tx
// Preserve any assessment and return the updated Summary
// I'll reuse LockReport and SetStatus in dispatch and handle assignment changes there
