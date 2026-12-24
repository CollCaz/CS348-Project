package donations

// TODO 6.1 Sanad
// Always pass open to listDonations for public requests
// Only admins can filter by open or closed

// TODO 6.2 Sanad
//   func createDonation(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (Donation, error)
//
// I'll provide this in 3.1
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// Validate before db.BeginTxx(ctx, nil)
// Defer tx.Rollback() after a successful begin and check tx.Commit()
// Audit donation.create against entity donation and its ID in the same tx
// Keep request details out of logs

// TODO 6.3 Sanad
//   func updateDonation(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (Donation, error)
//
// Validate supplied fields and use the same transaction rules for edits and closure
// Audit donation.update with the acting admin and preserve sql.ErrNoRows for 404
