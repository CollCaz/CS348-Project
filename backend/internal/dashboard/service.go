package dashboard

import (
	"context"

	"github.com/jmoiron/sqlx"
)

func summary(ctx context.Context, db *sqlx.DB) (Summary, error) {
	reports, err := countReports(ctx, db)
	if err != nil {
		return Summary{}, err
	}
	fleet, err := countFleet(ctx, db)
	if err != nil {
		return Summary{}, err
	}
	return Summary{Reports: reports, Fleet: fleet}, nil
}
