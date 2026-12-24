package ambulances

// TODO 3.3 Sanad
// I'll handle registration, sessions and origin checks
// Use Handler with DB *sqlx.DB and methods taking (w http.ResponseWriter, r *http.Request)
//
//   List    GET   /api/ambulances       admin or officer  200 page
//   Create  POST  /api/ambulances       admin             201 Ambulance
//   Update  PATCH /api/ambulances/{id}  admin             200 Ambulance
//
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Use httpx from 1.6 for JSON, pagination and errors
// Reject malformed or oversized bodies, wrong types, unknown fields and extra JSON
// Filter by operational_status and include unavailable vehicles
// Positive page and limit default to 1 and 20 with limit at most 100
// Return items, page, limit and total with [] for empty items
//
// 400 for invalid input including nonpositive IDs, bad filters, nulls or empty patches
// 401 without a session and 403 for wrong role or ownership
// 404 for missing vehicles, 409 for conflicts and generic 500 otherwise

// TODO 3.5 Sanad
//   UpdateLocation  PUT /api/ambulances/{id}/location  200 Ambulance
// Pass the admin or paramedic from the session to the ownership check
