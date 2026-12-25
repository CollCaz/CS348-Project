# Frontend API contract

This reference restates IMPLEMENTATION.md §6 for frontend development. It does not add endpoints or change the approved API.

## Shared behavior

- Base path is /api. Use same-origin requests and credentials: same-origin.
- State-changing requests require Origin matching APP_ORIGIN, default http://localhost:8080.
- The browser sends the HttpOnly session cookie. Never read or store a token in browser storage.
- IDs are JSON numbers. References are UUID strings. Timestamps are RFC3339 UTC. Fields use snake_case.
- Paginated responses are {items, page, limit, total}. Defaults are page 1 and limit 20. Maximum limit is 100. Empty items is [].
- Errors are {error:{code,message,fields?}}. Validation errors on submitted values name each invalid field in fields, for example contact_phone or location.latitude. Malformed JSON, wrong types, unknown fields and bad query filters return no fields. The frontend translates code and field names to Arabic. Statuses are 400 invalid input, 401 unauthenticated, 403 forbidden, 404 missing or concealed, 409 conflict, 429 rate limited, 500 unexpected error. Health can return 503.
- Roles are admin, officer, paramedic. “Own” means owned by the signed-in user or their active assignment.

## Authentication

~~~ts
type User = {
  id: number;
  name: string;
  email: string;
  phone: string;
  role: "admin" | "officer" | "paramedic";
  is_active: boolean;
};

type CurrentUser = User & {
  responder?: {
    id: number; // profile ID, distinct from user ID
    duty_status: "on_duty" | "off_duty";
    ambulance: null | { id: number; unit_number: string };
  };
};
~~~

| Method and path | Access | Request | Response | Status |
| --- | --- | --- | --- | --- |
| GET /api/health | Public | — | 200 {status:"ok"} or 503 | Implemented |
| POST /api/auth/login | Public | {email,password} | 200 User and sets cookie | Implemented |
| GET /api/auth/me | A/O/P | — | 200 CurrentUser | Implemented |
| POST /api/auth/logout | A/O/P | — | 204 and clears cookie | Implemented |
| POST /api/auth/change-password | A/O/P | {current_password,new_password} | 200 {status:"ok"}, clears cookie and revokes sessions | Implemented |

Login returns the safe User fields. Unknown email, incorrect password, and inactive account share a 401 invalid_credentials response. Passwords are 8–128 characters and are never trimmed. Login is rate limited to 10 requests per minute per direct client IP. After changing a password, send the user to sign in again.

## Public reports and tracking

~~~ts
type LocationInput = {
  latitude: number;
  longitude: number;
  source: "gps" | "manual";
  accuracy?: number;
  address?: string;
};
type Receipt = { reference: string; status: string; created_at: string };
type Tracking = { reference: string; status: string; created_at: string; updated_at: string };
~~~

| Method and path | Access | Request | Response | Status |
| --- | --- | --- | --- | --- |
| POST /api/reports | Public | {contact_phone,category,description,location:LocationInput} | 201 Receipt | Implemented |
| GET /api/tracking/{reference} | Public | UUID path | 200 Tracking | Implemented |

Categories are traffic_accident, medical_emergency, injury, other. Phone is 3–20 characters with digits, an optional leading plus and ordinary separators. Description is 5–2000 characters. Coordinates must be finite, latitude -90..90 and longitude -180..180. Zero is valid. Optional accuracy must be finite and nonnegative. Address is optional, maximum 300 characters. Tracking never returns report ID, location, phone, description, staff, or assignment details. Malformed UUID is 400, unknown valid UUID is 404. Tracking rate limit is 60 requests per minute per direct IP.

## Reports and dispatch

~~~ts
type ReportSummary = {
  id: number; reference: string; category: string; status: string;
  priority: string | null; created_at: string; updated_at: string;
};
type Assignment = {
  id: number; report_id: number; ambulance_id: number; responder_id: number;
  assigned_by: number; status: "active" | "completed" | "cancelled";
  assigned_at: string; ended_at: string | null; report_status: string;
  unit_number: string; responder_name: string;
};
type Candidate = {
  ambulance_id: number; unit_number: string; responder_id: number;
  responder_name: string; distance_meters: number;
  estimated_duration_seconds: number | null;
};
type RouteResult = {
  available: boolean;
  origin: { latitude: number; longitude: number };
  origin_updated_at: string; // last known vehicle location, not live
  destination: { latitude: number; longitude: number };
  geometry: null | { type: "LineString"; coordinates: [number, number][] };
  distance_meters: number | null;
  estimated_duration_seconds: number | null;
  reason?: string;
};
~~~

| Method and path | Access | Request | Response | Status |
| --- | --- | --- | --- | --- |
| GET /api/reports | A/O | Optional status, category, priority, page, limit | Page<ReportSummary> | Implemented |
| GET /api/reports/{id} | A/O/P own active assignment | Positive ID | Report detail | Implemented |
| PATCH /api/reports/{id} | A | Optional contact_phone,category,description,priority,location | ReportSummary | Implemented |
| POST /api/reports/{id}/review | A/O | {category,priority} | ReportSummary | Implemented |
| POST /api/reports/{id}/cancel | A/O | Empty JSON object | ReportSummary | Implemented |
| GET /api/reports/{id}/candidates | A/O | Reviewed report ID | {ranking_method,candidates:Candidate[]} | Implemented |
| POST /api/reports/{id}/assignments | A/O | {ambulance_id} | 201 Assignment | Implemented |
| GET /api/assignments | A/O/P own | Optional status, page, limit | Page<Assignment> | Implemented |
| GET /api/assignments/{id}/route | A/O/P own active | Positive ID | RouteResult | Implemented |
| POST /api/assignments/{id}/cancel | A/O | Positive ID | Updated assignment | Implemented |
| POST /api/assignments/{id}/progress | P own active | {status:"en_route" or "arrived" or "completed"} | Updated assignment | Implemented |

Report statuses are pending, reviewed, assigned, en_route, arrived, completed, cancelled. Priorities are low, medium, high, critical. Only pending reports can be reviewed. Admins can edit report details until the report is completed or cancelled; later edits return 409. Editing keeps the status and reviewer. Omitted or null fields stay unchanged, and location is replaced as a whole. Priority cannot be edited before review. Pending, reviewed and assigned reports can be cancelled through the report route. Cancelling an assigned report also ends its active assignment. Assignment cancellation is allowed before arrival. Progress accepts the next state only.

Report detail adds contact_phone, description, assessment, location, ordered history, and nullable active_assignment. Paramedics can see detail only during their own active assignment. Historical assignment access does not grant report detail access. Pending lists sort oldest first, reviewed lists by priority then oldest, other or mixed lists newest first. Ties sort by ID. Route geometry uses GeoJSON [longitude, latitude]. If routing is unavailable, preserve known endpoints, set available false, and include a reason. Candidate ranking uses travel_time or distance. If the full routing batch fails, use distance for all candidates and null durations.

## Staff and fleet

~~~ts
type Ambulance = {
  id: number; unit_number: string; plate_number: string;
  operational_status: "operational" | "out_of_service";
  latitude: number | null; longitude: number | null;
  location_updated_at: string | null;
  responder_id: number | null; responder_name: string | null;
  available: boolean; // derived dispatch eligibility
  reason: string | null; // out_of_service, unallocated, inactive, off_duty, missing_location, busy
};
~~~

| Method and path | Access | Request | Response | Status |
| --- | --- | --- | --- | --- |
| GET /api/users | A | Optional role, active, page, limit | Page<User>; paramedics include responder | Implemented |
| POST /api/users | A | {name,email,phone,password,role} | 201 User | Implemented |
| PATCH /api/users/{id} | A | Optional name,email,phone,is_active,ambulance_id | User | Implemented |
| POST /api/users/{id}/reset-password | A | {new_password} | 200 {} | Implemented |
| GET /api/ambulances | A/O | Optional operational_status,page,limit | Page of ambulances with responder and derived availability | Implemented |
| POST /api/ambulances | A | {unit_number,plate_number,operational_status?} | 201 Ambulance | Implemented |
| PATCH /api/ambulances/{id} | A | Optional unit_number,plate_number,operational_status | Ambulance | Implemented |
| PUT /api/ambulances/{id}/location | A/P own allocated | {latitude,longitude} | Updated ambulance | Implemented |
| PUT /api/responders/me/duty | P | {duty_status:"on_duty" or "off_duty"} | Own responder profile | Implemented |

Role is immutable through user PATCH. For paramedic allocation, omitted ambulance_id keeps current assignment and explicit null clears it. Busy allocation, duty, disabling, or out-of-service changes return 409.

## Donations, notifications, dashboard, audit

~~~ts
type Donation = {
  id: number; blood_group: string; hospital: string; contact_phone: string;
  description: string; status: "open" | "closed"; created_at: string;
};
type Notification = {
  id: number; report_id: number | null; message: string;
  read_at: string | null; created_at: string;
};
~~~

| Method and path | Access | Request | Response | Status |
| --- | --- | --- | --- | --- |
| GET /api/donations | Public | page, limit | Page<Donation> of open requests | Implemented |
| GET /api/admin/donations | A | Optional status,page,limit | Page<Donation> | Implemented |
| POST /api/donations | A | {blood_group,hospital,contact_phone,description} | 201 Donation | Implemented |
| PATCH /api/donations/{id} | A | Optional donation fields | Donation | Implemented |
| GET /api/notifications | A/O/P own | unread=true/false, page, limit | Page<Notification> | Implemented |
| PATCH /api/notifications/{id}/read | A/O/P own | Empty JSON object | Notification | Implemented |
| GET /api/admin/dashboard | A | — | Dashboard counts | Implemented |
| GET /api/admin/audit-logs | A | user_id,action,entity_type,entity_id,page,limit | Page of audit events | Implemented |

Dashboard returns reports counts for pending, reviewed, assigned, en_route, arrived, completed, cancelled, and fleet counts for total, operational, out_of_service, available, active_assignments. Counts are integers and include zero. Notification messages are fixed and minimal: New report, New assignment, Assignment cancelled. Do not put report details in messages.

## Backend implementation snapshot

Every route above is registered in the Go server as of 25 Dec 2026. Present normal loading, empty, unauthorized, conflict, rate-limit, and unavailable states.
