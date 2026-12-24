package users

// TODO 3.2 Sanad
//   func listUsers(ctx context.Context, q sqlx.ExtContext, role string, active *bool, page, limit int) ([]User, int, error)
//   func insertUser(ctx context.Context, tx *sqlx.Tx, user User, hash string) (User, error)
//
// Use parameterized queries with explicit columns and the caller's DB or tx
// List by user ID with the filtered total before pagination
// Empty role and nil active skip those filters
// Store password_hash and default is_active to true
// Only paramedics get a responder_profiles row, initially off_duty and unallocated
// Update supplied fields only and reset only password_hash
// Preserve sql.ErrNoRows and PostgreSQL conflict codes

// TODO 3.4 Sanad
//   func ResponderForUser(ctx context.Context, q sqlx.ExtContext, userID int64) (Responder, error)
//
// Find responder_profiles by user_id and include the allocated ambulance
// Return sql.ErrNoRows for a missing profile
// Keep every user when joining profiles and ambulances for the staff list
// Use profile IDs for dispatch_assignments.responder_id and user IDs for sessions
// Change ambulance_id and duty_status on the profile without touching history
