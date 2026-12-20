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

At this stage, [the readiness endpoint](http://localhost:8080/api/health)
returns HTTP 503 and Compose marks the app unhealthy. The server is running,
but its database connection is still pending implementation.

Run the Go tests independently of PostgreSQL with the on-demand tooling image.

```sh
docker compose run --rm --build tools go test ./...
```

Stop the services with `docker compose down`. This preserves the database
volume. Changing the password in `.env` does not update an existing database.
