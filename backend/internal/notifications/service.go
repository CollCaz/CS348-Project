package notifications

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// The caller owns the transaction and rolls back on any error.
// Keep report details out of the messages.

func NotifyNewReport(ctx context.Context, tx *sqlx.Tx, reportID int64) error {
	return insertForOfficers(ctx, tx, reportID, "New report")
}

func NotifyAssigned(ctx context.Context, tx *sqlx.Tx, assignmentID int64) error {
	return insertForParamedic(ctx, tx, assignmentID, "New assignment")
}

func NotifyCancelled(ctx context.Context, tx *sqlx.Tx, assignmentID int64) error {
	return insertForParamedic(ctx, tx, assignmentID, "Assignment cancelled")
}
