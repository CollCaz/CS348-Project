package ambulances

// TODO 3.3 Sanad
// Use parameterized queries and explicit columns from migrations/00001_initial_schema.sql
//
//   func listAmbulances(ctx context.Context, q sqlx.ExtContext, status string, page, limit int) ([]Ambulance, int, error)
//   func ByID(ctx context.Context, q sqlx.ExtContext, id int64) (Ambulance, error)
//
// Keep unallocated vehicles when joining responder_profiles and users
// Empty status means all vehicles and the total is the filtered count before pagination
// Order by ambulance ID and return sql.ErrNoRows for a missing ID in ByID
// Use the caller's tx for writes and read the result back with ByID in that tx
// Keep PostgreSQL unique violations identifiable for the service

// TODO 3.5 Sanad
// Update both coordinates and location_updated_at together on the ambulance
// Use the database time and keep only the last known location

// TODO 3.6 Sanad
// Share the availability check across listAmbulances, ByID and these two queries
//
//   func Eligible(ctx context.Context, q sqlx.ExtContext) ([]Ambulance, error)
//   func CountAvailable(ctx context.Context, q sqlx.ExtContext) (int, error)
//
// Determine the first reason a vehicle is unavailable in this order
// out_of_service   The ambulance isn't operational
// unallocated      There's no linked profile
// inactive         The linked user isn't an active paramedic
// off_duty         The paramedic isn't on_duty
// missing_location  Either coordinate or the timestamp is missing or invalid
// busy              An active assignment uses the vehicle or profile
//
// Only vehicles with no reason are available
// Don't expire old locations or count completed or cancelled assignments as busy
// Eligible returns all available vehicles without pagination or ranking
// CountAvailable counts the same set in PostgreSQL for the dashboard
// I'll call Eligible for ranking and ByID in my dispatch transaction after locking
// Always read through q so I can recheck availability with the same transaction
