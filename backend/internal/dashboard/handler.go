package dashboard

// TODO 8.3 Sanad
// I'll register the route and handle sessions
// Use Handler with DB *sqlx.DB
//
//   Get  GET /api/admin/dashboard  admin  200 Summary
//   func (h Handler) Get(w http.ResponseWriter, r *http.Request)
//
// I'll provide auth.CurrentUser(ctx context.Context) (auth.User, bool) in 2.3
// Check the session user's Role before calling summary
// Return 401 without a session and 403 unless the role is admin
// This takes no body, filters or pagination
// Use httpx for JSON and errors and keep 500 responses generic
