package notifications

// TODO 7.1 Amjad
//   func NotifyNewReport(ctx context.Context, tx *sqlx.Tx, reportID int64) error
//   func NotifyAssigned(ctx context.Context, tx *sqlx.Tx, assignmentID int64) error
//   func NotifyCancelled(ctx context.Context, tx *sqlx.Tx, assignmentID int64) error
//
// Keep notifications in the app only
// Use insertForOfficers with "New report" on submission
// Use insertForParamedic with "New assignment" or "Assignment cancelled"
// Keep the report ID in report_id and never put report details in messages or logs
//
// I'll call these in 9.1 after writing the report or assignment in the same tx
// I'll also call NotifyCancelled when cancelling a report ends its assignment
// Use my tx for every read and write and return any error so I can roll back
// Leave starting and finishing the transaction to me
