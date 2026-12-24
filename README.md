# Emergency and Ambulance Services

**Academic demo only.** Use synthetic data. This project cannot contact emergency services.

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
only on `127.0.0.1:8080`. It waits for PostgreSQL before starting the app.
The server validates its settings, allows up to 10 seconds for its initial
database check and applies pending Goose migrations before serving requests.
SQL files in `migrations/` are embedded in the binary, so rebuild after edits.
[The readiness endpoint](http://localhost:8080/api/health) returns HTTP 200
with `{"status":"ok"}` when PostgreSQL responds and HTTP 503 during an outage.
The server checks again on each request.

## HTTP handlers

Health is the only registered route so far. State-changing requests require
one `Origin` header matching `APP_ORIGIN` exactly, including on login. The local
default is `http://localhost:8080`. If you use a local development proxy,
set `APP_ORIGIN` to the browser's origin and forward `/api` with that header intact.

Use `internal/httpx` in handlers.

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

## Tests

Run the Go tests independently of PostgreSQL with the on-demand tooling image.

```sh
docker compose run --rm --build tools go test ./...
```

Run the PostgreSQL migration checks against the dedicated test database.
Each test creates and removes its own schema, including its Goose history.

```sh
docker compose up -d --wait db
docker compose run --rm --build tools go test -count=1 -tags=integration ./...
```

Stop the services with `docker compose down`. This preserves the database
volume. Changing the password in `.env` does not update an existing database.
