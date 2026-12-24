package notifications

// TODO 7.2 Amjad
// I'll register both routes and handle sessions and origin checks
// Use Handler with DB *sqlx.DB and methods taking (w http.ResponseWriter, r *http.Request)
//
//   List  GET /api/notifications  200 page
//
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Admins, officers and paramedics can only access their own notifications
// Pass the session user's ID to both queries and reject client supplied owner IDs
// Use httpx for pagination, JSON and errors
// Accept unread=true or unread=false once or omit it for all
// Page and limit default to 1 and 20 and must be positive with limit at most 100
// Return items, page, limit and total with [] for empty items
// 400 for invalid input, 401 without a session and generic 500 for unexpected errors

// TODO 7.3 Amjad
//   MarkRead  PATCH /api/notifications/{id}/read  200 Notification
//
// Take only a positive int64 notification ID from the path
// Return the same read_at on repeat requests
// Return 404 for missing and other users' notifications
