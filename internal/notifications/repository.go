package notifications

// TODO 7.1 Amjad
//   func insertForOfficers(ctx context.Context, tx *sqlx.Tx, reportID int64, message string) error
//   func insertForParamedic(ctx context.Context, tx *sqlx.Tx, assignmentID int64, message string) error
//
// Use parameters and explicit columns throughout
// Insert one notifications row per recipient with user_id, report_id and message
// Leave read_at null and use the database defaults for id and created_at
// Include only active officers and allow zero recipients
//
// For the paramedic get report_id and responder_id from dispatch_assignments by ID
// Match responder_id to responder_profiles.id and use the profile's user_id
// Ignore current vehicle allocation and include cancelled assignments
// Return an error if the assignment or recipient is missing

// TODO 7.2 Amjad
//   func listNotifications(ctx context.Context, q sqlx.ExtContext, userID int64, unread *bool, page, limit int) ([]Notification, int, error)
//
// Filter both items and total by user_id and unread before pagination
// nil includes all, true means unread and false means read
// Sort newest first by created_at then id descending

// TODO 7.3 Amjad
//   func markRead(ctx context.Context, q sqlx.ExtContext, userID, id int64) (Notification, error)
//
// Match both user_id and notification id in one atomic update
// Set read_at from database time only if null and return the saved Notification
// Preserve sql.ErrNoRows for missing and other users' notifications
