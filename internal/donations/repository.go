package donations

// TODO 6.1 Sanad
// Use blood_donation_requests from migrations/00001_initial_schema.sql
// Use parameterized queries with explicit columns
//
//   func listDonations(ctx context.Context, q sqlx.ExtContext, status string, page, limit int) ([]Donation, int, error)
//
// An empty status means all requests for the admin list
// Apply the same status filter to the rows and the total before pagination
// Show newest requests first using created_at then id to break ties
// An empty page still needs the full filtered total

// TODO 6.2 Sanad
//
//   func insertDonation(ctx context.Context, tx *sqlx.Tx, actorID int64, in CreateInput) (Donation, error)
//
// Set created_by to the admin's user ID
// Let PostgreSQL set the ID, created_at and default open status
// Return the saved request using the fields in model.go

// TODO 6.3 Sanad
//
//   func patchDonation(ctx context.Context, tx *sqlx.Tx, id int64, in UpdateInput) (Donation, error)
//
// Update only the supplied fields in one write and return the updated request
// Preserve created_by and created_at even when another admin edits the request
// Return sql.ErrNoRows if the ID doesn't exist
// Closing a request changes its status and keeps the row
