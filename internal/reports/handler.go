package reports

// TODO 4.1 Amjad
// I'll register the routes and handle origin checks and rate limits
// Use Handler with DB *sqlx.DB and these methods taking (w http.ResponseWriter, r *http.Request)
//
//   Submit  POST /api/reports
//
// Allow anonymous submission and return 201 with Receipt
// Use my httpx helpers from 1.6 for JSON, pagination and errors
// Reject oversized or malformed bodies, wrong types, unknown fields and extra JSON
// Use 400 for invalid input, 409 for a duplicate reference and a generic 500 for unexpected errors
// I'll rate limit both public routes and return 429 when the limit is reached

// TODO 4.2 Amjad
//   Track  GET /api/tracking/{reference}
//
// Allow anonymous tracking and return 200 with Tracking
// Return 400 for a malformed UUID and 404 for an unknown one

// TODO 4.3 Amjad
//   List  GET /api/reports
//   Get   GET /api/reports/{id}
//
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Use its ID and Role for all staff actions
// Return 401 without a session and 403 for the wrong role
// Require a positive int64 path ID and use 404 for a missing report
//
// List is for officers and admins with optional status, category and priority filters
// Default to page 1 and limit 20 with positive values and a maximum limit of 100
// Return 200 with items, page, limit and total
// Use [] for items on an empty page
// Get returns 200 with Detail for officers, admins or the actively assigned paramedic
// Use 404 for a paramedic without that active assignment

// TODO 4.4 Amjad
//   Review  POST /api/reports/{id}/review
//
// Only officers can review a report
// Decode ReviewInput and return 200 with Summary or 409 for ErrConflict

// TODO 4.5 Amjad
//   Cancel  POST /api/reports/{id}/cancel
//
// Allow officers and admins only and take the actor ID from the session
// Return 200 with Summary or 409 for ErrConflict
// Leave assignment cancellation and route registration to me
