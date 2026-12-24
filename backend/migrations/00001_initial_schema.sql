-- +goose Up
CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL CHECK (char_length(name) BETWEEN 2 AND 100),
    email text NOT NULL UNIQUE CHECK (email = lower(email) AND email <> '' AND email !~ '[[:space:]]'),
    phone text NOT NULL CHECK (char_length(phone) BETWEEN 3 AND 20),
    password_hash text NOT NULL,
    role text NOT NULL CHECK (role IN ('admin', 'officer', 'paramedic')),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE ambulances (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    unit_number text NOT NULL UNIQUE CHECK (char_length(unit_number) BETWEEN 1 AND 30),
    plate_number text NOT NULL UNIQUE CHECK (char_length(plate_number) BETWEEN 1 AND 30),
    operational_status text NOT NULL DEFAULT 'operational'
        CHECK (operational_status IN ('operational', 'out_of_service')),
    latitude double precision CHECK (latitude BETWEEN -90 AND 90),
    longitude double precision CHECK (longitude BETWEEN -180 AND 180),
    location_updated_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (num_nonnulls(latitude, longitude, location_updated_at) IN (0, 3))
);

CREATE TABLE responder_profiles (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users,
    ambulance_id bigint UNIQUE REFERENCES ambulances,
    duty_status text NOT NULL DEFAULT 'off_duty' CHECK (duty_status IN ('on_duty', 'off_duty'))
);

CREATE TABLE emergency_reports (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    reference uuid NOT NULL UNIQUE,
    contact_phone text NOT NULL CHECK (char_length(contact_phone) BETWEEN 3 AND 20),
    category text NOT NULL CHECK (category IN ('traffic_accident', 'medical_emergency', 'injury', 'other')),
    description text NOT NULL CHECK (char_length(description) BETWEEN 5 AND 2000),
    priority text CHECK (priority IN ('low', 'medium', 'high', 'critical')),
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'reviewed', 'assigned', 'en_route', 'arrived', 'completed', 'cancelled')),
    reviewed_by bigint REFERENCES users,
    reviewed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (num_nonnulls(priority, reviewed_by, reviewed_at) IN (0, 3)),
    -- Cancellation can happen before or after review.
    CHECK (status = 'cancelled' OR (status = 'pending') = (priority IS NULL))
);

CREATE INDEX reports_status_created ON emergency_reports (status, created_at, id);
CREATE INDEX reports_priority ON emergency_reports (priority);
CREATE INDEX reports_created ON emergency_reports (created_at, id);

CREATE TABLE report_locations (
    report_id bigint PRIMARY KEY REFERENCES emergency_reports,
    latitude double precision NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude double precision NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    source text NOT NULL CHECK (source IN ('gps', 'manual')),
    accuracy double precision CHECK (accuracy >= 0 AND accuracy < 'Infinity'::double precision),
    address text CHECK (char_length(address) <= 300)
);

CREATE TABLE dispatch_assignments (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    report_id bigint NOT NULL REFERENCES emergency_reports,
    ambulance_id bigint NOT NULL REFERENCES ambulances,
    responder_id bigint NOT NULL REFERENCES responder_profiles,
    assigned_by bigint NOT NULL REFERENCES users,
    status text NOT NULL CHECK (status IN ('active', 'completed', 'cancelled')),
    assigned_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz,
    CHECK ((status = 'active') = (ended_at IS NULL))
);

CREATE UNIQUE INDEX active_assignment_report ON dispatch_assignments (report_id) WHERE status = 'active';
CREATE UNIQUE INDEX active_assignment_ambulance ON dispatch_assignments (ambulance_id) WHERE status = 'active';
CREATE UNIQUE INDEX active_assignment_responder ON dispatch_assignments (responder_id) WHERE status = 'active';

CREATE INDEX assignments_report ON dispatch_assignments (report_id);
CREATE INDEX assignments_ambulance ON dispatch_assignments (ambulance_id);
CREATE INDEX assignments_responder ON dispatch_assignments (responder_id);
CREATE INDEX assignments_assigned_by ON dispatch_assignments (assigned_by);

CREATE TABLE status_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    report_id bigint NOT NULL REFERENCES emergency_reports,
    status text NOT NULL
        CHECK (status IN ('pending', 'reviewed', 'assigned', 'en_route', 'arrived', 'completed', 'cancelled')),
    changed_by bigint REFERENCES users,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX history_report_created ON status_history (report_id, created_at, id);

CREATE TABLE notifications (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users,
    report_id bigint REFERENCES emergency_reports,
    message text NOT NULL,
    read_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX notifications_user_created ON notifications (user_id, created_at, id);

CREATE TABLE blood_donation_requests (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    blood_group text NOT NULL CHECK (blood_group IN ('A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-')),
    hospital text NOT NULL CHECK (char_length(hospital) BETWEEN 1 AND 150),
    contact_phone text NOT NULL CHECK (char_length(contact_phone) BETWEEN 3 AND 20),
    description text NOT NULL CHECK (char_length(description) BETWEEN 5 AND 2000),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_by bigint NOT NULL REFERENCES users,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX donations_status ON blood_donation_requests (status);

CREATE TABLE audit_logs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users,
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_created ON audit_logs (created_at, id);
CREATE INDEX audit_user_created ON audit_logs (user_id, created_at, id);

CREATE TABLE sessions (
    token_hash text PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX sessions_user ON sessions (user_id);
CREATE INDEX sessions_expiry ON sessions (expires_at);

-- +goose Down
DROP TABLE sessions;
DROP TABLE audit_logs;
DROP TABLE blood_donation_requests;
DROP TABLE notifications;
DROP TABLE status_history;
DROP TABLE dispatch_assignments;
DROP TABLE report_locations;
DROP TABLE emergency_reports;
DROP TABLE responder_profiles;
DROP TABLE ambulances;
DROP TABLE users;
