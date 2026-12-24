package notifications

// TODO 7.2 Amjad
// Notification returns only id, report_id, message, read_at and created_at
// Use int64 IDs and time.Time in RFC3339 UTC
// Keep report_id and read_at nullable with *int64 and *time.Time
// read_at stays null until the first read
// Keep user_id and report details private
