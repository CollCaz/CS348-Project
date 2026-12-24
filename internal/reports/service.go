package reports

// TODO 4.1 Amjad
//
//   func submit(ctx context.Context, db *sqlx.DB, in SubmitInput) (Receipt, error)
//
// Validate the input from model.go before writing anything
// Generate a UUID v4 in Go using crypto/rand before inserting the report
// The database has no default for reference and the caller can't supply it
//
// For submission, review and cancellation use db.BeginTxx(ctx, nil) and check the error
// Defer tx.Rollback() and use the same tx for every step
// Return on the first error and check tx.Commit() before returning success
//
// Call insertReport then AppendHistory with pending and a nil actor in the same tx
// I'll use that report ID in the same tx to notify active officers in 9.1
// Skip staff audit for anonymous submission

// TODO 4.2 Amjad
// Validate the UUID format before calling track
// Never include the reference, phone, description or location in logs or errors

// TODO 4.3 Amjad
// Validate the filters against model.go before calling listReports
// Pass the signed in user to reportDetail and never accept an owner ID from the client

// TODO 4.4 Amjad
//
//   func review(ctx context.Context, db *sqlx.DB, officerID, id int64, in ReviewInput) (Summary, error)
//
// I'll provide this helper in 3.1
//
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// The officer confirms or corrects the category and chooses priority manually
// Validate both before starting the transaction then call LockReport first
// Only pending can move to reviewed
// Call saveReview then AppendHistory with reviewed and the officer's user ID
// Audit report.review with entity report and its ID in the same tx
// Use one package error ErrConflict for blocked transitions
// Roll back the whole change if any step fails including history or audit

// TODO 4.5 Amjad
//
//   func cancel(ctx context.Context, db *sqlx.DB, actorID, id int64) (Summary, error)
//
// LockReport first and only cancel pending or reviewed reports in this task
// Use SetStatus with cancelled and audit report.cancel in the same tx
// SetStatus already writes the history entry
// Return ErrConflict for other states and never delete a report
// I'll handle assigned reports in 5.5 by closing the assignment in the same tx
// I'll also handle dispatch progress and wire the notifications
