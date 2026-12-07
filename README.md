# All-The-Go

A small Go API built with Gin and a PostgreSQL connection pool using pgx v5.
It serves a JSON Hello World response at `GET /`.

## Local development

Use the Go version in [go.mod](go.mod) and an existing PostgreSQL database.
Copy [.env.example](.env.example), then update `DATABASE_URL` in `.env` to
match your database.

```sh
cp .env.example .env
# Edit DATABASE_URL in .env before running the commands below.
set -a
. ./.env
set +a
go run ./cmd/app
```

The API listens on `127.0.0.1:8080` by default. To change the address or run Gin
in release mode:

```sh
GIN_MODE=release go run ./cmd/app -addr 127.0.0.1:8081
```

The app reads environment variables and does not load `.env` automatically.
If you use the VS Code task **All-The-Go: API**, make sure its environment has
`DATABASE_URL` set.

## Docker

The [Dockerfile](Dockerfile) builds the Go binary and runs it as a non-root user
on Alpine. Export `DATABASE_URL` as shown above, using a hostname the container
can reach. For PostgreSQL on a macOS host with Docker Desktop, use
`host.docker.internal`. If PostgreSQL runs in another container, use its service
name in the URL and pass `--network` to join the same Docker network.

```sh
docker build -t all-the-go .
docker run --rm -p 127.0.0.1:8080:8080 -e DATABASE_URL -e DB_STARTUP_TIMEOUT all-the-go
```

Database settings are passed at runtime. The image does not include `.env`.

## PostgreSQL configuration

| Variable             | Purpose                                                              |
| -------------------- | -------------------------------------------------------------------- |
| `DATABASE_URL`       | Required PostgreSQL connection string with TLS and pool options.     |
| `DB_STARTUP_TIMEOUT` | Time limit for checking the connection at startup. Defaults to `5s`. |

The example connection string sets a maximum of 10 connections, a minimum of
zero, a lifetime of `1h`, an idle timeout of `30m`, and a connection timeout of
five seconds. See the [pgxpool documentation](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool#ParseConfig)
for the available options.

The server opens one pool and pings PostgreSQL before it accepts HTTP requests.
It exits if the configuration or connection check fails and closes the pool
after HTTP shutdown. The Hello World handler does not query the database.

The example uses `sslmode=disable` for local development. For a remote database,
use the provider's TLS settings, such as `sslmode=verify-full` with the correct
CA certificate. The app does not require CGo or the PostgreSQL C client library.

## Endpoint

```sh
curl http://127.0.0.1:8080/
```

`GET /` returns HTTP 200 with this JSON body:

```json
{"message": "Hello World"}
```

## Order listing

The Order repository reads sample orders from memory and can filter them by
item name and total price. The handler returns the full list as JSON.
`GET /orders` is registered only in the handler test; the running API still
serves `GET /`.

Run the Order tests without starting PostgreSQL:

```sh
go test -v ./internal/repository ./internal/handler
```

## Where to make changes

- [cmd/app](cmd/app): entry point and listen address flag.
- [internal/config](internal/config): environment configuration and validation.
- [internal/database](internal/database): PostgreSQL pool and connection check.
- [internal/dto](internal/dto): order, item, and filter types.
- [internal/handler](internal/handler): Hello World and Order HTTP handlers.
- [internal/repository](internal/repository): sample orders and filter logic.
- [internal/router](internal/router): route registration and HTTP contract tests.
- [internal/middleware](internal/middleware): JSON panic recovery.
- [internal/server](internal/server): HTTP timeouts and graceful shutdown.
- [internal/service](internal/service): Order listing service.

## Go backend exercises

[Practice 30 backend exercises](internal/exercises/README.md) with separate
service, repository, and test scaffolds. Each exercise includes fixtures that
can be run without PostgreSQL or changes to the main router.

Five exercises are complete: [Cart total](internal/exercises/starter/carttotal),
[Strict user JSON](internal/exercises/starter/createuser),
[Product lookup](internal/exercises/starter/productbyid),
[Configuration defaults](internal/exercises/starter/configdefaults), and
[Shipping fee boundaries](internal/exercises/starter/shippingfee). The other
25 exercises are ready to implement.

```sh
go test -v ./internal/exercises/starter/carttotal \
  ./internal/exercises/starter/createuser \
  ./internal/exercises/starter/productbyid \
  ./internal/exercises/starter/configdefaults \
  ./internal/exercises/starter/shippingfee
```

## Git hooks

After cloning, run `sh scripts/install-hooks.sh` once to enable the repository's
local Git hooks.

- [Pre-commit](.githooks/pre-commit) formats staged Go files with `gofmt` and runs
  `go vet ./...`. If a file needs formatting and contains unstaged edits, the
  hook stops without overwriting them.
- [Pre-push](.githooks/pre-push) runs `go test ./...`, `go vet ./...`, and
  `go build ./...` against the commit being pushed. A failed check blocks the push.

## Checks

```sh
go test -race ./...
go vet ./...
go build ./...
```

Configuration and connection cancellation tests do not need a running
PostgreSQL instance. To run the integration test, set `TEST_DATABASE_URL` to a
reachable test database:

```sh
TEST_DATABASE_URL="$DATABASE_URL" go test -v ./internal/database
```

The integration test runs `Ping` and `SELECT 1` without modifying data or schema.
