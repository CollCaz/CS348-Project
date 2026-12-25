package donations

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/CollCaz/CS348-Project/internal/audit"
	"github.com/jmoiron/sqlx"
)

var (
	errInvalidInput = errors.New("invalid donation input")
	bloodGroups     = []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"}
	phonePattern    = regexp.MustCompile(`^\+?[0-9 ().-]+$`)
)

func validStatus(status string) bool { return status == "open" || status == "closed" }

func validPhone(phone string) bool {
	return textBetween(phone, 3, 20) && phonePattern.MatchString(phone) && strings.ContainsAny(phone, "0123456789")
}

// textBetween counts characters like the schema and rejects NUL, which PostgreSQL cannot store.
func textBetween(s string, shortest, longest int) bool {
	n := utf8.RuneCountInString(s)
	return n >= shortest && n <= longest && !strings.ContainsRune(s, 0)
}

// normalize trims every field and reports whether the input is valid.
func (in *CreateInput) normalize() bool {
	for _, field := range []*string{&in.BloodGroup, &in.Hospital, &in.ContactPhone, &in.Description} {
		*field = strings.TrimSpace(*field)
	}
	return slices.Contains(bloodGroups, in.BloodGroup) && textBetween(in.Hospital, 1, 150) &&
		validPhone(in.ContactPhone) && textBetween(in.Description, 5, 2000)
}

// normalize checks supplied fields only and rejects empty patches.
func (in *UpdateInput) normalize() bool {
	if *in == (UpdateInput{}) {
		return false
	}
	for _, field := range []*optionalText{&in.BloodGroup, &in.Hospital, &in.ContactPhone, &in.Description, &in.Status} {
		field.Value = strings.TrimSpace(field.Value)
	}
	return (!in.BloodGroup.Set || slices.Contains(bloodGroups, in.BloodGroup.Value)) &&
		(!in.Hospital.Set || textBetween(in.Hospital.Value, 1, 150)) &&
		(!in.ContactPhone.Set || validPhone(in.ContactPhone.Value)) &&
		(!in.Description.Set || textBetween(in.Description.Value, 5, 2000)) &&
		(!in.Status.Set || validStatus(in.Status.Value))
}

func createDonation(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (Donation, error) {
	if !in.normalize() {
		return Donation{}, errInvalidInput
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Donation{}, err
	}
	defer tx.Rollback()

	d, err := insertDonation(ctx, tx, actorID, in)
	if err != nil {
		return Donation{}, err
	}
	if err := audit.Append(ctx, tx, actorID, "donation.create", "donation", d.ID); err != nil {
		return Donation{}, err
	}
	if err := tx.Commit(); err != nil {
		return Donation{}, err
	}
	return d, nil
}

func updateDonation(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (Donation, error) {
	if !in.normalize() {
		return Donation{}, errInvalidInput
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Donation{}, err
	}
	defer tx.Rollback()

	d, err := patchDonation(ctx, tx, id, in)
	if err != nil {
		return Donation{}, err
	}
	if err := audit.Append(ctx, tx, actorID, "donation.update", "donation", id); err != nil {
		return Donation{}, err
	}
	if err := tx.Commit(); err != nil {
		return Donation{}, err
	}
	return d, nil
}
