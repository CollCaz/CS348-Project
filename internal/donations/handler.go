package donations

// TODO 6.1 Sanad
// I'll register the routes and handle session and origin checks
// Use Handler with DB *sqlx.DB and these methods taking (w http.ResponseWriter, r *http.Request)
//
//   List       GET /api/donations
//   ListAdmin  GET /api/admin/donations
//
// List is public and only returns open requests
// ListAdmin returns all requests unless the admin filters by status
// Use my httpx helpers from 1.6 for JSON, pagination and errors
// Default to page 1 and limit 20 with positive values and a maximum limit of 100
// Return 200 with items, page, limit and total
// Use [] for items when the page is empty
//
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Require the admin role for ListAdmin, Create and Update
// Return 401 without a session and 403 for officers and paramedics
// Use 400 for invalid input and keep unexpected errors generic with 500

// TODO 6.2 Sanad
//   Create  POST /api/donations
//
// Decode CreateInput and take the actor ID from the session
// Reject malformed or oversized bodies, extra JSON, wrong types and unknown fields
// Return 201 with the new open Donation

// TODO 6.3 Sanad
//   Update  PATCH /api/donations/{id}
//
// Require a positive int64 path ID and decode UpdateInput with the same checks
// Close a request with {"status":"closed"} on this route
// Don't add a delete endpoint
// Return 200 with the updated Donation or 404 for a missing request
