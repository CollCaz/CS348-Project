package users

// TODO 3.2 Sanad
// I'll handle registration, sessions and origin checks
// Use Handler with DB *sqlx.DB and methods taking (w http.ResponseWriter, r *http.Request)
//
//   List           GET   /api/users                      200 page
//   Create         POST  /api/users                      201 User
//   Update         PATCH /api/users/{id}                 200 User
//   ResetPassword  POST  /api/users/{id}/reset-password  200 {}
//
// All four require admin access
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Use the session user's ID and Role for the actor and a positive path ID for the target
//
// Use httpx from 1.6 for JSON, pagination and errors
// Reject malformed or oversized bodies, wrong types, unknown fields and extra JSON
// List accepts optional role and active filters
// Page and limit must be positive and default to 1 and 20 with a maximum limit of 100
// Return items, page, limit and total with [] for empty items
//
// 400 for invalid input including empty patches, role changes and nulls except ambulance_id
// 401 without a session and 403 for the wrong role
// 404 for missing users or ambulances and 409 for duplicate emails or blocked changes
// Keep 500 errors generic

// TODO 3.4 Sanad
//   SetDuty  PUT /api/responders/me/duty  200 Responder
// Paramedics can only change their own duty using their session user ID
// Keep allocation in the admin PATCH
