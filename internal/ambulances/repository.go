package ambulances

// TODO 3.3 Sanad
//   func listAmbulances(ctx context.Context, q sqlx.ExtContext, status string, page, limit int) ([]Ambulance, int, error)
//   func ByID(ctx context.Context, q sqlx.ExtContext, id int64) (Ambulance, error)
//
// Use explicit columns and parameters
// Keep unallocated vehicles when joining responder_profiles and users
// Order by ID and count filtered matches before pagination
// Empty status means all vehicles
// After a write return ByID from the same tx
// Preserve sql.ErrNoRows and unique violations

// TODO 3.5 Sanad
// Save both coordinates and location_updated_at together using database time
// Keep only the latest location

// TODO 3.6 Sanad
//   func Eligible(ctx context.Context, q sqlx.ExtContext) ([]Ambulance, error)
//   func CountAvailable(ctx context.Context, q sqlx.ExtContext) (int, error)
//
// Share one availability check across all four reads through q
// Use the first matching reason or null when available
//
//   out_of_service    Vehicle isn't operational
//   unallocated       No linked profile
//   inactive          Linked user isn't an active paramedic
//   off_duty          Paramedic isn't on_duty
//   missing_location  Missing or invalid coordinates or timestamp
//   busy              Active dispatch_assignments row for vehicle or profile
//
// Locations don't expire
// Eligible returns every available vehicle without ranking or pagination
// CountAvailable counts that set in PostgreSQL for the dashboard
// I'll rank candidates and recheck ByID under lock in my dispatch transaction
