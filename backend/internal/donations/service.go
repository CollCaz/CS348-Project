package donations

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/CollCaz/CS348-Project/internal/audit"
	"github.com/CollCaz/CS348-Project/internal/httpx"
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

// normalize trims every field and returns the invalid ones.
func (in *CreateInput) normalize() httpx.FieldErrors {
	for _, field := range []*string{&in.BloodGroup, &in.Hospital, &in.ContactPhone, &in.Description} {
		*field = strings.TrimSpace(*field)
	}
	var fields httpx.FieldErrors
	fields.Check(slices.Contains(bloodGroups, in.BloodGroup), "blood_group", "Choose a listed blood group")
	fields.Check(textBetween(in.Hospital, 1, 150), "hospital", "Use 1 to 150 characters")
	fields.Check(validPhone(in.ContactPhone), "contact_phone", "Use 3 to 20 characters with digits and ordinary phone separators")
	fields.Check(textBetween(in.Description, 5, 2000), "description", "Use 5 to 2000 characters")
	return fields
}

// normalize checks supplied fields only and rejects empty patches.
func (in *UpdateInput) normalize() httpx.FieldErrors {
	var fields httpx.FieldErrors
	if *in == (UpdateInput{}) {
		fields.Check(false, "body", "Provide at least one field")
		return fields
	}
	for _, field := range []*optionalText{&in.BloodGroup, &in.Hospital, &in.ContactPhone, &in.Description, &in.Status} {
		field.Value = strings.TrimSpace(field.Value)
	}
	fields.Check(!in.BloodGroup.Set || slices.Contains(bloodGroups, in.BloodGroup.Value), "blood_group", "Choose a listed blood group")
	fields.Check(!in.Hospital.Set || textBetween(in.Hospital.Value, 1, 150), "hospital", "Use 1 to 150 characters")
	fields.Check(!in.ContactPhone.Set || validPhone(in.ContactPhone.Value), "contact_phone", "Use 3 to 20 characters with digits and ordinary phone separators")
	fields.Check(!in.Description.Set || textBetween(in.Description.Value, 5, 2000), "description", "Use 5 to 2000 characters")
	fields.Check(!in.Status.Set || validStatus(in.Status.Value), "status", "Use open or closed")
	return fields
}

func createDonation(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (Donation, error) {
	if fields := in.normalize(); len(fields) > 0 {
		return Donation{}, httpx.InvalidFields(errInvalidInput, fields)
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
	if fields := in.normalize(); len(fields) > 0 {
		return Donation{}, httpx.InvalidFields(errInvalidInput, fields)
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
