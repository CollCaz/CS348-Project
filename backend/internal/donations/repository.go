package donations

import (
	"context"

	"github.com/jmoiron/sqlx"
)

const donationColumns = "id, blood_group, hospital, contact_phone, description, status, created_at"

func listDonations(ctx context.Context, q sqlx.ExtContext, status string, page, limit int) ([]Donation, int, error) {
	const from = " FROM blood_donation_requests WHERE ($1::text = '' OR status = $1)"
	var total int
	if err := sqlx.GetContext(ctx, q, &total, "SELECT count(*)"+from, status); err != nil {
		return nil, 0, err
	}

	items := []Donation{}
	err := sqlx.SelectContext(ctx, q, &items, "SELECT "+donationColumns+from+
		" ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3", status, limit, (page-1)*limit)
	for i := range items {
		items[i].CreatedAt = items[i].CreatedAt.UTC()
	}
	return items, total, err
}

func insertDonation(ctx context.Context, tx *sqlx.Tx, actorID int64, in CreateInput) (Donation, error) {
	var d Donation
	err := tx.GetContext(ctx, &d, `INSERT INTO blood_donation_requests
		(blood_group, hospital, contact_phone, description, created_by) VALUES ($1, $2, $3, $4, $5)
		RETURNING `+donationColumns, in.BloodGroup, in.Hospital, in.ContactPhone, in.Description, actorID)
	d.CreatedAt = d.CreatedAt.UTC()
	return d, err
}

func patchDonation(ctx context.Context, tx *sqlx.Tx, id int64, in UpdateInput) (Donation, error) {
	var d Donation
	err := tx.GetContext(ctx, &d, `UPDATE blood_donation_requests SET
			blood_group = COALESCE($2, blood_group), hospital = COALESCE($3, hospital),
			contact_phone = COALESCE($4, contact_phone), description = COALESCE($5, description),
			status = COALESCE($6, status)
		WHERE id = $1 RETURNING `+donationColumns, id, in.BloodGroup.pointer(), in.Hospital.pointer(),
		in.ContactPhone.pointer(), in.Description.pointer(), in.Status.pointer())
	d.CreatedAt = d.CreatedAt.UTC()
	return d, err
}
