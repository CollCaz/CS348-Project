package users

// TODO 3.2 Sanad
// I'll register the routes and handle session and origin checks
// Use Handler with DB *sqlx.DB and these methods taking (w http.ResponseWriter, r *http.Request)
//
//   List           GET   /api/users
//   Create         POST  /api/users
//   Update         PATCH /api/users/{id}
//   ResetPassword  POST  /api/users/{id}/reset-password
//
// All four are admin only
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Use its ID and Role for the actor and the positive path ID for the target
// Use the shared httpx helpers from 1.6 for JSON, pagination and errors
// Reject malformed or oversized bodies, extra JSON, unknown fields and empty patches
// Reject null except for ambulance_id and never accept a role change
//
// List accepts optional role and active filters and positive page and limit
// Default to page 1 and limit 20 with a maximum limit of 100
// Return items, page, limit and total with an empty array when there are no matches
// Return 201 with User on create and 200 with User on update
// Return 200 with an empty JSON object on reset
//
// Use 400 for invalid input and 401 for a missing session
// Use 403 for the wrong role and 404 for a missing user or ambulance
// Use 409 for duplicate email, allocation conflicts and blocked changes
// Keep unexpected errors generic with 500

// TODO 3.4 Sanad
// Add SetDuty with the same handler signature for PUT /api/responders/me/duty
// Only accept a paramedic's own duty change using the session user ID
// Return 200 with the updated Responder
// Use the existing staff update for allocation and keep it admin only
