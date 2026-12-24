package notifications

import "time"

type Notification struct {
	ID        int64      `json:"id"`
	ReportID  *int64     `db:"report_id" json:"report_id"`
	Message   string     `json:"message"`
	ReadAt    *time.Time `db:"read_at" json:"read_at"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
}

func (n *Notification) toUTC() {
	n.CreatedAt = n.CreatedAt.UTC()
	if n.ReadAt != nil {
		*n.ReadAt = n.ReadAt.UTC()
	}
}
