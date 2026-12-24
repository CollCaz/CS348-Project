package donations

// TODO 6.1 Sanad
// Donation returns id, blood_group, hospital, contact_phone, description, status and created_at
// Use snake_case JSON, int64 IDs and time.Time in RFC3339 UTC
// Keep created_by private

// TODO 6.2 Sanad
// CreateInput requires four fields after trimming
//   blood_group    A+, A-, B+, B-, AB+, AB-, O+ or O-
//   hospital       1 to 150 characters
//   description    5 to 2000 characters
//   contact_phone  3 to 20 characters with digits, optional leading + and ordinary separators

// TODO 6.3 Sanad
// UpdateInput accepts any of those fields plus status open or closed
// Keep omitted fields and reject nulls or empty patches
