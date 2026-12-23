package donations

// TODO 6.1 Sanad
// Use listDonations for both lists
// Always pass open for the public list even if the caller asks for closed
// Only the admin list can use an optional open or closed filter

// TODO 6.2 Sanad
//
//   func createDonation(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (Donation, error)
//
// I'll provide these helpers in 1.5 and 3.1
//
//   database.WithTx(ctx context.Context, db *sqlx.DB, fn func(*sqlx.Tx) error) error
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// Validate the fields in model.go before opening the transaction
// Use the same tx for the insert and audit so both roll back on failure
// Audit donation.create with entity donation and the new request ID
// Keep phone numbers and request details out of logs
// Only return the saved request after a successful commit

// TODO 6.3 Sanad
//
//   func updateDonation(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (Donation, error)
//
// Reuse the create checks for each field provided and validate status if sent
// Use the same transaction and audit rules for edits including closing a request
// Audit donation.update with the acting admin's ID and the request ID
// Preserve sql.ErrNoRows so the handler can return 404
