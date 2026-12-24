package reports

// TODO 4.1 Amjad
//   func insertReport(ctx context.Context, tx *sqlx.Tx, reference string, in SubmitInput) (int64, Receipt, error)
//   func AppendHistory(ctx context.Context, tx *sqlx.Tx, reportID int64, status string, changedBy *int64) error
//
// Use parameters, explicit columns and the caller's tx
// Insert one pending emergency_reports row without assessment and one report_locations row
// Return the report ID and Receipt
// AppendHistory writes one status_history entry with nil actor for submission

// TODO 4.2 Amjad
//   func track(ctx context.Context, q sqlx.ExtContext, reference string) (Tracking, error)
//
// Select only Tracking fields by reference
// Preserve sql.ErrNoRows on missing records throughout

// TODO 4.3 Amjad
//   func listReports(ctx context.Context, q sqlx.ExtContext, filters Filters, page, limit int) ([]Summary, int, error)
//   func reportDetail(ctx context.Context, q sqlx.ExtContext, id int64, actor auth.User) (Detail, error)
//
// Count filtered matches before pagination and break created_at ties by ID
// For pending show oldest first
// Reviewed by priority from critical to low then oldest first
// All other or mixed statuses newest first
//
// Admins and officers can read all reports
// For paramedics require an active dispatch_assignments row for this report
// Match responder_id to responder_profiles.id and the profile's user_id to actor.ID
// Past assignments and vehicle allocation alone grant no access
// After authorization order history by created_at then id

// TODO 4.4 Amjad
//   func LockReport(ctx context.Context, tx *sqlx.Tx, id int64) (Summary, error)
//   func saveReview(ctx context.Context, tx *sqlx.Tx, officerID, id int64, in ReviewInput) (Summary, error)
//
// LockReport uses FOR UPDATE
// Save reviewed status, category, priority, reviewed_by, reviewed_at and updated_at together
// Use database time and return the updated Summary

// TODO 4.5 Amjad
//   func SetStatus(ctx context.Context, tx *sqlx.Tx, id int64, status string, actorID int64) (Summary, error)
//
// The caller locks and validates the transition
// Update status and updated_at, preserve assessment and call AppendHistory once in the same tx
// I'll reuse LockReport and SetStatus in dispatch
