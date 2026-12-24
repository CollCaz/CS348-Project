package reports

// TODO 4.1 Amjad
//   func submit(ctx context.Context, db *sqlx.DB, in SubmitInput) (Receipt, error)
//
// Validate input and generate reference as a UUID v4 with crypto/rand
// Reject client references and supply the UUID on insert
//
// For all writes use db.BeginTxx(ctx, nil) and check the error
// Defer tx.Rollback() and check tx.Commit() before returning success
// Keep insertReport and AppendHistory together with pending status and nil actor
// Skip staff audit here and I'll notify active officers in the same tx in 9.1

// TODO 4.2 Amjad
// Validate the UUID before calling track
// Keep references, phones, descriptions and locations out of logs and errors

// TODO 4.3 Amjad
// Validate Filters before listReports and use only the session user for reportDetail

// TODO 4.4 Amjad
//   func review(ctx context.Context, db *sqlx.DB, officerID, id int64, in ReviewInput) (Summary, error)
//
// I'll provide this in 3.1
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// The officer confirms or corrects category and selects priority manually
// Validate both then use LockReport first in the transaction
// Only pending can move to reviewed
// Keep saveReview, AppendHistory and audit together using the officer's ID
// Audit report.review against entity report and its ID
// Return ErrConflict on blocked transitions and roll back on any failure

// TODO 4.5 Amjad
//   func cancel(ctx context.Context, db *sqlx.DB, actorID, id int64) (Summary, error)
//
// LockReport first and only cancel pending or reviewed reports
// SetStatus writes cancelled and history together
// Audit report.cancel in the same tx and never delete reports
// Return ErrConflict for other states
// I'll handle assigned reports and their active assignments in 5.5
