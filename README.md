# Auth Service

A Go HTTP API for email and password authentication. Each login creates an independent
session in PostgreSQL. Sessions survive server restarts, and signing out on one device
leaves other sessions active.

**Tech stack** · Go (`net/http`), PostgreSQL 19, pgx, bcrypt, Goose, Docker Compose

## Quick start

You need Git and Docker with the Compose plugin. Run the commands in Bash or Git Bash on Windows.

```bash
git clone https://github.com/kimkachailo/auth-service.git
cd auth-service
cp .env.example .env
```

Set `POSTGRES_PASSWORD` in `.env` before the first start. Use a local test password without spaces.

```bash
docker compose up -d --build
docker compose ps -a
curl -i http://127.0.0.1:8000/health
```

Compose waits for PostgreSQL, runs the [Goose migrations](migrations/), then starts the API.
`migrator` should show **Exited (0)**. The health endpoint returns `200 OK` and `{"status":"ok"}`.

## API reference

| Method | Path | Access | Success |
| --- | --- | --- | --- |
| GET | `/` | Public | `200` Welcome message |
| GET | `/health` | Public | `200` HTTP server status |
| POST | `/signup` | Public | `201` User ID and email |
| POST | `/login` | Public | `200` Session token and expiry |
| GET | `/users/me` | Bearer token | `200` User ID, email, and creation time |
| POST | `/logout` | Bearer token | `204` Empty body |

Signup and login accept one JSON object with `email` and `password` (8 KiB maximum).

- **Email** — Use a bare address. The service trims whitespace, lowercases the address,
  and checks that it fits in 254 bytes.
- **Signup password** — Use 8–72 characters from `A–Z`, `a–z`, `0–9`, and `!@#$%^&*`.
  Include at least one uppercase letter, one digit, and one symbol.

### Try a session

Register a test account and log in. If the account already exists, skip the signup request.

```bash
base=http://127.0.0.1:8000
body='{"email":"alex@example.com","password":"Coffee42!"}'

curl -i -H 'Content-Type: application/json' -d "$body" "$base/signup"
curl -i -H 'Content-Type: application/json' -d "$body" "$base/login"
```

The login response includes a token and its expiry time.

```json
{"token":"<session-token>","expiresAt":"2026-12-26T11:05:00Z"}
```

Replace `<session-token>` with the returned token and continue in the same shell.

```bash
token='<session-token>'
curl -i -H "Authorization: Bearer $token" "$base/users/me"          # 200 OK
curl -i -X POST -H "Authorization: Bearer $token" "$base/logout"   # 204 No Content
curl -i -H "Authorization: Bearer $token" "$base/users/me"          # 401 Unauthorized
```

Errors use plain text. Common responses include `400` for invalid input, `401` for invalid
credentials or sessions, `409` for a duplicate email, `413` for oversized credentials,
and `415` for an unsupported content type.

## Architecture

[app.Run](internal/app/app.go) creates a shared pgx pool and wires the repositories,
authentication service, and HTTP handlers together.

| Package | Responsibility |
| --- | --- |
| [api](internal/api) | Routes, JSON handling, and bearer token middleware |
| [service](internal/service/auth.go) | Password verification, token generation, expiry checks, and logout |
| [repository](internal/repository) | PostgreSQL queries and in-memory implementations for tests |
| [domain](internal/domain) | User and session types and shared errors |

Passwords are hashed with bcrypt. Each session stores a SHA-256 hash of the random token.
On protected requests, the service hashes the supplied token to find the session and check its expiry.

## Development

[Compose](docker-compose.yml) publishes the API on `127.0.0.1:8000` and PostgreSQL on
`127.0.0.1:5433` by default. Set `APP_PORT` and `POSTGRES_PORT` in `.env`
to change the [default host ports](.env.example). [configs/main.yml](configs/main.yml) sets the internal HTTP port
(`8080`), timeouts, and session lifetime (`1h`).

| Make target | Equivalent command |
| --- | --- |
| `make up` | `docker compose up -d --build` |
| `make ps` | `docker compose ps -a` |
| `make logs` | `docker compose logs -f` |
| `make down` | `docker compose down` |
| `make build` | `docker compose build` |
| `make test` | `go test ./...` |
| `make vet` | `go vet ./...` |

`make down` keeps the PostgreSQL volume. To inspect applied migrations while the database
is running, use `docker compose run --rm migrator status`.

To run the API directly, set `DB_DSN` in your shell for a database with migrations applied,
then run `go run ./cmd/auth-service` from the repository root. The Go process listens on port `8080`.

### Testing

Use Go 1.26.5 or later with race detector support to run the [CI checks](.github/workflows/default.yml).

```sh
go vet ./...
go test -race ./...
```

The tests use in-memory repositories. [TestSessionLifecycle](internal/api/session_test.go)
verifies that revoking one session leaves a second session active.
