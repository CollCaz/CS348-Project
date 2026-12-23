package users

// TODO 3.2 Sanad
// Validate the inputs from model.go before writing anything
//
//   func createUser(ctx context.Context, db *sqlx.DB, actorID int64, in CreateInput) (User, error)
//   func updateUser(ctx context.Context, db *sqlx.DB, actorID, id int64, in UpdateInput) (User, error)
//   func resetPassword(ctx context.Context, db *sqlx.DB, actorID, id int64, password string) error
//
// I'll provide these helpers in 1.5, 2.1, 2.2 and 3.1
//
//   database.WithTx(ctx context.Context, db *sqlx.DB, fn func(*sqlx.Tx) error) error
//   auth.HashPassword(password string) (string, error)
//   auth.RevokeSessions(ctx context.Context, tx *sqlx.Tx, userID int64) error
//   audit.Append(ctx context.Context, tx *sqlx.Tx, actorID int64, action, entityType string, entityID int64) error
//
// Hash the password before opening the transaction for create or reset
// Use one transaction per change including profile creation and audit
// Revoke all the target user's sessions on deactivation or password reset
// Audit user.create, user.update or user.reset_password with entity user and its ID
// Return any error so the whole change rolls back and check the commit result
//
// Before disabling an admin lock all active admins in ID order
// Recheck the count under lock and return 409 if this would disable the last one
// For a paramedic lock the allocated ambulance then the profile then the user
// Use FOR UPDATE and recheck the allocation after locking
// Return 409 if the allocation changed or an active assignment blocks deactivation

// TODO 3.4 Sanad
//
//   func setDuty(ctx context.Context, db *sqlx.DB, userID int64, in DutyInput) (Responder, error)
//
// Only admins can change allocation and only paramedics can change their own duty
// Follow the same lock order for duty and allocation changes
// When moving a paramedic lock both ambulances in ID order before the profile
// Never take another paramedic's ambulance or give one paramedic two vehicles
// Check active dispatch_assignments for the profile or either affected ambulance
// Return 409 if busy when changing allocation or going off duty
// Being on duty without an ambulance still leaves the paramedic unavailable
// Include allocation in user.update and audit responder.duty with entity responder and its profile ID
