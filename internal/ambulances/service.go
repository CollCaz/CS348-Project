package ambulances

// TODO 3.3 Sanad
// Validate the fields in model.go before opening a transaction
//
//   func createAmbulance(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (Ambulance, error)
//   func updateAmbulance(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (Ambulance, error)
//
// I'll provide this helper in 3.1
//
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// Start each change with db.BeginTxx(ctx, nil) and check the error
// Defer tx.Rollback() and use the same tx for checks, writes and audit
// Lock the ambulance with FOR UPDATE before editing it
// Check for an active dispatch_assignments row before taking it out of service
// Return 409 if it's in use or if a unit or plate number is taken
// Keep the vehicle record even when it's out of service
// Audit ambulance.create or ambulance.update with entity ambulance and its ID
// Return on the first error and check tx.Commit() before returning success

// TODO 3.5 Sanad
//
//   func updateLocation(ctx context.Context, db *sqlx.DB, actor auth.User, id int64, in LocationInput) (Ambulance, error)
//
// An admin can update any vehicle and a paramedic can only update their own
// For paramedics lock the ambulance then the profile and check ownership in the tx
// Match the profile's user_id to actor.ID and its ambulance_id to the path ID
// Return 403 if the paramedic no longer has this vehicle
// Allow location changes even while assigned
// Audit ambulance.location in the same tx and keep coordinates out of logs
// Amjad handles the map and GPS and I'll handle dispatch
