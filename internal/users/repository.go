package users

// TODO 3.2 Sanad
// Use migrations/00001_initial_schema.sql for the column names and constraints
// Use parameterized queries with explicit columns and pass in the caller's DB or tx
//
//   func listUsers(ctx context.Context, q sqlx.ExtContext, role string, active *bool, page, limit int) ([]User, int, error)
//   func insertUser(ctx context.Context, tx *sqlx.Tx, user User, hash string) (User, error)
//
// Empty role and nil active mean no filter
// Order by user ID and return the filtered total before pagination
// Store only the hash and let is_active default to true
// For a paramedic also insert one responder_profiles row with the new user ID
// Leave it off_duty with no ambulance
//
// For edits only write fields that were sent and return the updated user
// For resets only replace password_hash
// Keep the locking and active assignment checks in the same tx as the write
// Preserve sql.ErrNoRows and the PostgreSQL error code for conflicts

// TODO 3.4 Sanad
// I'll wire this into /api/auth/me using the paramedic's session user ID
//
//   func ResponderForUser(ctx context.Context, q sqlx.ExtContext, userID int64) (Responder, error)
//
// Look up responder_profiles by user_id and include the ambulance if allocated
// Return sql.ErrNoRows for a missing profile
// For the staff list join these fields in the list query so we keep all users
// Use the profile ID for dispatch_assignments.responder_id and the user ID for sessions
// Update ambulance_id and duty_status on the profile only
// Never change past assignments when the current allocation changes
