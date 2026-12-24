package donations

// TODO 6.1 Sanad
// Use listDonations for both lists
// Always pass open for the public list even if the caller asks for closed
// Only the admin list can use an optional open or closed filter

// TODO 6.2 Sanad
//
//   func createDonation(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (Donation, error)
//
// I'll provide this helper in 3.1
//
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// Validate the fields in model.go before opening the transaction
// Start with db.BeginTxx(ctx, nil) and check the error
// Defer tx.Rollback() and use the same tx for the insert and audit
// Audit donation.create with entity donation and the new request ID
// Keep phone numbers and request details out of logs
// Return on the first error and only return the saved request if tx.Commit() succeeds

// TODO 6.3 Sanad
//
//   func updateDonation(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (Donation, error)
//
// Reuse the create checks for each field provided and validate status if sent
// Use the same transaction and audit rules for edits including closing a request
// Audit donation.update with the acting admin's ID and the request ID
// Preserve sql.ErrNoRows so the handler can return 404
