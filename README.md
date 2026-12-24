# Emergency and Ambulance Services

**Academic demo only.** Use synthetic data. This project cannot contact emergency services.

The Go module, migrations and Dockerfile live in `backend/`; the React app is
in `frontend/`. Run all Docker Compose commands from the repository root.

## Local backend

Install Docker with Compose. Copy `.env.example` to `.env` and replace
`CHANGE_ME` with a URL-safe local password before the first start.

```sh
docker compose up -d --build
docker compose ps
```

PostgreSQL creates `ambulance` and the dedicated `ambulance_test` database
when it initializes the volume. It has no published host port.

Compose uses the server's default listen address `:8080` and publishes it
only on `127.0.0.1:8080`. The app serves the compiled frontend and API from the
same origin. Client-side routes fall back to the frontend index, while unknown
`/api` routes remain HTTP 404. Compose waits for PostgreSQL before starting the app.
The server validates its settings, allows up to 10 seconds for its initial
database check and applies pending Goose migrations before serving requests.
SQL files in `backend/migrations/` are embedded in the binary, so rebuild after edits.
[The readiness endpoint](http://localhost:8080/api/health) returns HTTP 200
with `{"status":"ok"}` when PostgreSQL responds and HTTP 503 during an outage.
The server checks again on each request.

For frontend development with Vite on `http://localhost:5173`, run:

```sh
docker compose -f compose.yaml -f frontend/compose.dev.yaml up --build
```

The override changes the app origin and exposes Vite only on loopback. The
production-style Compose setup serves the built frontend at `http://localhost:8080`.

## Seed the first administrator

Start PostgreSQL with `docker compose up -d --wait db`, then provide a synthetic
email and a password of 8 to 128 characters. Run the command explicitly.

```sh
read -r -p "Admin email: " SEED_ADMIN_EMAIL
read -r -s -p "Admin password: " SEED_ADMIN_PASSWORD
printf '\n'
export SEED_ADMIN_EMAIL SEED_ADMIN_PASSWORD
docker compose run --rm --build -e SEED_ADMIN_EMAIL -e SEED_ADMIN_PASSWORD app /usr/local/bin/seed-admin
unset SEED_ADMIN_EMAIL SEED_ADMIN_PASSWORD
```

The command creates an active admin account when the email is unused. Repeating
it with the same email and password succeeds without changes. It stops if the
email belongs to another account or the password differs. Sign in through the
frontend at `http://localhost:8080` when staff routes are registered, or use the API.

## HTTP handlers

`POST /api/auth/login` accepts email and password, returns the active staff
profile and sets an HTTP-only session cookie. Invalid credentials return the
same 401 response.

`POST /api/auth/logout` revokes the current session and clears its cookie.
It returns HTTP 204 on success and HTTP 401 without a valid session.

`POST /api/auth/change-password` accepts `current_password` and `new_password`
as JSON strings. An incorrect current password or invalid replacement returns
HTTP 400. Success returns HTTP 200 with `{"status":"ok"}`, clears the cookie
and revokes all sessions for that account. Sign in again with the new password.

State-changing requests require one `Origin` header matching `APP_ORIGIN`
exactly, including on login. The local
default is `http://localhost:8080`. If you use a local development proxy,
set `APP_ORIGIN` to the browser's origin and forward `/api` with that header intact.

Use `backend/internal/httpx` in handlers.

- `ReadJSON(w, r, &input)` accepts one JSON object up to 64 KiB. Use a request
  struct and validate required fields, allowed nulls and business rules separately.
- `ParsePagination(r)` returns `page, limit, err`. Defaults are 1 and 20 with a
  maximum limit of 100. Return HTTP 400 if either input helper fails.
- `WriteJSON(w, status, value)` sends up to 4 MiB of JSON. Use an empty slice for
  empty lists and HTTP 204 for a response without a body.
- `WriteError(w, status, code, message, fields)` takes a public message and a
  `map[string]string` of field errors or `nil`. HTTP 500 always uses a generic message.

Once registered, login and report submission each allow 10 requests per minute
per direct client IP. Tracking allows 60 across all references. Each action tracks
up to 1,024 IPs in memory per window. Excess requests receive HTTP 429.
Clients behind the same proxy share its limits.

## Staff audit events

Admins can use `GET /api/admin/audit-logs` to list events newest first.
Combine exact filters for `user_id` (the actor), `action`, `entity_type` and
`entity_id` (the target). For example, `?user_id=5&entity_type=user&entity_id=9`
shows actions by staff member 5 on account 9. Pagination defaults to
`page=1&limit=20` with a maximum limit of 100.

Call `audit.Append(ctx, tx, actorID, action, entityType, entityID)` before
committing a staff change. Pass the same transaction and the signed-in user's
ID. For example, an admin editing another account uses `user.update`, `user`
and the edited account's ID. Keep personal data out of the labels. Return
any error so the change rolls back with its audit entry.

## Tests

Run the Go tests independently of PostgreSQL with the on-demand tooling image.

```sh
docker compose run --rm --build tools go test ./...
```

Run the integration suite against the dedicated `ambulance_test` database.

```sh
docker compose up -d --wait db
docker compose run --rm --build tools go test -count=1 -tags=integration ./...
```

For database tests, put `//go:build integration` at the top of a separate
`_test.go` file followed by a blank line. Import
`github.com/CollCaz/CS348-Project/internal/testutil` and call
`db := testutil.NewDB(t)` once per test. It returns a `*sqlx.DB` with a fresh
schema and the real Goose migrations applied. Use unqualified table names.
The helper closes the pool and removes the schema when the test finishes.
It requires `TEST_DATABASE_URL` to point to `ambulance_test` and `DATABASE_URL`
to point to a different database.

Check Go code and list files that need formatting.

```sh
docker compose run --rm --build tools go vet -tags=integration ./...
docker compose run --rm --build tools gofmt -l cmd internal migrations
```

Stop the services with `docker compose down`. This preserves the database
volume. Changing the password in `.env` does not update an existing database.
