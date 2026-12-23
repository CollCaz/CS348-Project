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
The server validates its settings and allows up to 10 seconds for its
initial database check.
[The readiness endpoint](http://localhost:8080/api/health) returns HTTP 200
with `{"status":"ok"}` when PostgreSQL responds and HTTP 503 during an outage.
The server checks again on each request.

Run the Go tests independently of PostgreSQL with the on-demand tooling image.

```sh
docker compose run --rm --build tools go test ./...
```

Stop the services with `docker compose down`. This preserves the database
volume. Changing the password in `.env` does not update an existing database.
