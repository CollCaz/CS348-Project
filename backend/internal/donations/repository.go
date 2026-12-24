package donations

// TODO 6.1 Sanad
//   func listDonations(ctx context.Context, q sqlx.ExtContext, status string, page, limit int) ([]Donation, int, error)
//
// Use parameters and explicit columns from blood_donation_requests
// Empty status includes all requests
// Sort newest first by created_at then id
// Count filtered matches before pagination even for empty pages

// TODO 6.2 Sanad
//   func insertDonation(ctx context.Context, tx *sqlx.Tx, actorID int64, in CreateInput) (Donation, error)
//
// Set created_by from actorID and use database defaults for id, created_at and open status

// TODO 6.3 Sanad
//   func patchDonation(ctx context.Context, tx *sqlx.Tx, id int64, in UpdateInput) (Donation, error)
//
// Write supplied fields together and return the saved request
// Preserve created_by and created_at and return sql.ErrNoRows for a missing ID
