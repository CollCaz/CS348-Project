package notifications

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

func insertForOfficers(ctx context.Context, tx *sqlx.Tx, reportID int64, message string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO notifications (user_id, report_id, message)
		SELECT id, $1, $2 FROM users WHERE role = 'officer' AND is_active`, reportID, message)
	return err
}

// The recipient comes from the assignment, not from who holds the vehicle now.
func insertForParamedic(ctx context.Context, tx *sqlx.Tx, assignmentID int64, message string) error {
	result, err := tx.ExecContext(ctx, `INSERT INTO notifications (user_id, report_id, message)
		SELECT p.user_id, a.report_id, $2
		FROM dispatch_assignments a JOIN responder_profiles p ON p.id = a.responder_id
		WHERE a.id = $1`, assignmentID, message)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err == nil && inserted == 0 {
		return sql.ErrNoRows
	}
	return err
}

func listNotifications(ctx context.Context, q sqlx.ExtContext, userID int64, unread *bool, page, limit int) ([]Notification, int, error) {
	const from = ` FROM notifications
		WHERE user_id = $1 AND ($2::boolean IS NULL OR (read_at IS NULL) = $2)`
	var total int
	if err := sqlx.GetContext(ctx, q, &total, "SELECT count(*)"+from, userID, unread); err != nil {
		return nil, 0, err
	}

	items := []Notification{}
	err := sqlx.SelectContext(ctx, q, &items, "SELECT id, report_id, message, read_at, created_at"+from+
		" ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4", userID, unread, limit, (page-1)*limit)
	for i := range items {
		items[i].toUTC()
	}
	return items, total, err
}

// markRead keeps the first read time and returns sql.ErrNoRows for other users' notifications.
func markRead(ctx context.Context, q sqlx.ExtContext, userID, id int64) (Notification, error) {
	var n Notification
	err := sqlx.GetContext(ctx, q, &n, `UPDATE notifications SET read_at = COALESCE(read_at, now())
		WHERE id = $1 AND user_id = $2
		RETURNING id, report_id, message, read_at, created_at`, id, userID)
	n.toUTC()
	return n, err
}
