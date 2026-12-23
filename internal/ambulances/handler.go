package ambulances

// TODO 3.3 Sanad
// I'll register the routes and handle session and origin checks
// Use Handler with DB *sqlx.DB and these methods taking (w http.ResponseWriter, r *http.Request)
//
//   List    GET   /api/ambulances
//   Create  POST  /api/ambulances
//   Update  PATCH /api/ambulances/{id}
//
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Use the session user's ID and Role and only allow admins to create or edit
// Admins and officers can list vehicles including unavailable ones
// Accept an optional operational_status filter and positive page and limit
// Default to page 1 and limit 20 with a maximum limit of 100
// Return items, page, limit and total with an empty array when there are no matches
// Return 201 with Ambulance on create and 200 with Ambulance on update
//
// Use the shared httpx helpers from 1.6 for JSON, pagination and errors
// Reject malformed or oversized bodies, extra JSON, unknown fields, nulls and empty patches
// Use 400 for invalid input including bad filters and nonpositive or malformed IDs
// Use 401 for a missing session and 403 for the wrong role or ownership
// Use 404 for a missing vehicle and 409 for conflicts
// Keep unexpected errors generic with 500

// TODO 3.5 Sanad
// Add UpdateLocation with the same handler signature for PUT /api/ambulances/{id}/location
// Only allow admins and paramedics and pass the session user to the ownership check
// Return 200 with the updated Ambulance including the server timestamp
