package dashboard

type ReportCounts struct {
	Pending   int `json:"pending"`
	Reviewed  int `json:"reviewed"`
	Assigned  int `json:"assigned"`
	EnRoute   int `db:"en_route" json:"en_route"`
	Arrived   int `json:"arrived"`
	Completed int `json:"completed"`
	Cancelled int `json:"cancelled"`
}

type FleetCounts struct {
	Total             int `json:"total"`
	Operational       int `json:"operational"`
	OutOfService      int `db:"out_of_service" json:"out_of_service"`
	Available         int `json:"available"`
	ActiveAssignments int `db:"active_assignments" json:"active_assignments"`
}

type Summary struct {
	Reports ReportCounts `json:"reports"`
	Fleet   FleetCounts  `json:"fleet"`
}
