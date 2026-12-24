package ambulances

// TODO 3.3 Sanad
//   func createAmbulance(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (Ambulance, error)
//   func updateAmbulance(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (Ambulance, error)
//
// I'll provide this in 3.1
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// Validate before db.BeginTxx(ctx, nil)
// Defer tx.Rollback() after a successful begin and check tx.Commit()
// Lock the vehicle with FOR UPDATE before edits
// Return 409 for duplicate numbers or taking an assigned vehicle out of service
// Keep the row and audit ambulance.create or ambulance.update against its ID
// Use entity ambulance in the same tx

// TODO 3.5 Sanad
//   func updateLocation(ctx context.Context, db *sqlx.DB, actor auth.User, id int64, in LocationInput) (Ambulance, error)
//
// Allow location updates even during active assignments
// Admins can update any vehicle
// For paramedics lock the vehicle then the profile
// Return 403 unless ambulance_id matches the path and user_id matches actor.ID
// Audit ambulance.location in the same tx and never log coordinates
// Amjad handles maps and GPS and I'll handle dispatch
