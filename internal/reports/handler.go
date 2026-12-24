package reports

// TODO 4.1 Amjad
// I'll register the routes, check origins and rate limit both public routes
// Use Handler with DB *sqlx.DB and methods taking (w http.ResponseWriter, r *http.Request)
//
//   Submit  POST /api/reports  public  201 Receipt
//
// Use httpx from 1.6 for JSON, pagination and errors
// Reject malformed or oversized bodies, wrong types, unknown fields and extra JSON
// 400 for invalid input, 409 for duplicate references, 429 for rate limits and generic 500 otherwise

// TODO 4.2 Amjad
//   Track  GET /api/tracking/{reference}  public  200 Tracking
// Return 400 for malformed UUIDs and 404 for unknown ones

// TODO 4.3 Amjad
//   List  GET /api/reports       admin or officer  200 page
//   Get   GET /api/reports/{id}  admin, officer or assigned paramedic  200 Detail
//
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Use the session user's ID and Role and positive int64 path IDs
// 401 without a session and 403 for the wrong role
// 404 for missing reports or paramedics without an active assignment to this report
//
// List supports Filters with positive page and limit defaulting to 1 and 20
// Limit can't exceed 100
// Return items, page, limit and total with [] for empty items

// TODO 4.4 Amjad
//   Review  POST /api/reports/{id}/review  officer only  200 Summary
// Decode ReviewInput and map ErrConflict to 409 for review and cancellation

// TODO 4.5 Amjad
//   Cancel  POST /api/reports/{id}/cancel  admin or officer  200 Summary
