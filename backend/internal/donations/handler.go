package donations

// TODO 6.1 Sanad
// I'll handle registration, sessions and origin checks
// Use Handler with DB *sqlx.DB and methods taking (w http.ResponseWriter, r *http.Request)
//
//   List       GET /api/donations        public  200 open requests
//   ListAdmin  GET /api/admin/donations  admin   200 all or filtered by status
//
// Use httpx from 1.6 for JSON, pagination and errors
// Reject malformed or oversized bodies, wrong types, unknown fields and extra JSON
// Positive page and limit default to 1 and 20 with limit at most 100
// Return items, page, limit and total with [] for empty items
//
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Use the session user's ID and Role for admin actions
// 400 for invalid input, 401 without a session, 403 for wrong role and generic 500 otherwise

// TODO 6.2 Sanad
//   Create  POST /api/donations  admin  201 open Donation
// Accept only CreateInput

// TODO 6.3 Sanad
//   Update  PATCH /api/donations/{id}  admin  200 updated Donation
// Require a positive int64 ID and return 404 if missing
// Close with {"status":"closed"} and keep the row
