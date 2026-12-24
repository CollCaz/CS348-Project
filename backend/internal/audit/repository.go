package audit

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

type event struct {
	ID         int64     `json:"id"`
	UserID     int64     `db:"user_id" json:"user_id"`
	Action     string    `json:"action"`
	EntityType string    `db:"entity_type" json:"entity_type"`
	EntityID   int64     `db:"entity_id" json:"entity_id"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

// Append records the staff action in the caller's transaction. Use fixed labels only.
func Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_logs (user_id, action, entity_type, entity_id)
		VALUES ($1, $2, $3, $4)`, actorID, action, entityType, entityID)
	return err
}

type filters struct {
	actorID    int64
	action     string
	entityType string
	entityID   int64
}

func list(ctx context.Context, db *sqlx.DB, f filters, page, limit int) ([]event, int, error) {
	const from = ` FROM audit_logs
		WHERE ($1::bigint = 0 OR user_id = $1)
		  AND ($2::text = '' OR action = $2)
		  AND ($3::text = '' OR entity_type = $3)
		  AND ($4::bigint = 0 OR entity_id = $4)`
	args := []any{f.actorID, f.action, f.entityType, f.entityID}
	var total int
	if err := db.GetContext(ctx, &total, "SELECT count(*)"+from, args...); err != nil {
		return nil, 0, err
	}

	items := []event{}
	query := "SELECT id, user_id, action, entity_type, entity_id, created_at" + from +
		" ORDER BY created_at DESC, id DESC LIMIT $5 OFFSET $6"
	err := db.SelectContext(ctx, &items, query, append(args, limit, (page-1)*limit)...)
	for i := range items {
		items[i].CreatedAt = items[i].CreatedAt.UTC()
	}
	return items, total, err
}
