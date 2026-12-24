package users

// TODO 3.2 Sanad
//   func createUser(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (User, error)
//   func updateUser(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (User, error)
//   func resetPassword(ctx context.Context, db *sqlx.DB, actorID, id int64, password string) error
//
// I'll provide these in 2.1, 2.2 and 3.1
//   auth.HashPassword(password string) (string, error)
//   auth.RevokeSessions(ctx context.Context, tx *sqlx.Tx, userID int64) error
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// Validate inputs and hash new passwords before db.BeginTxx(ctx, nil)
// Defer tx.Rollback() after a successful begin and check tx.Commit()
// Keep the user, profile, session changes and audit in one tx
// Revoke all target sessions on reset or deactivation
// Audit user.create, user.update or user.reset_password against user and its ID
//
// Lock active admins in ID order and recheck before disabling one
// Return 409 if this would disable the last admin
// For paramedics lock ambulance then profile then user with FOR UPDATE
// Recheck allocation under lock and return 409 for stale or blocked changes

// TODO 3.4 Sanad
//   func setDuty(ctx context.Context, db *sqlx.DB, userID int64, in DutyInput) (Responder, error)
//
// Keep the same lock order for allocation and duty changes
// For moves lock both ambulances in ID order before the profile
// Keep allocation one to one and reject taking an allocated vehicle
// Check active dispatch_assignments for the profile and either vehicle
// If busy return 409 on reallocation, removal, deactivation or going off duty
// On duty without a vehicle still means unavailable
// Include allocation in user.update
// Audit responder.duty against entity responder and its profile ID
