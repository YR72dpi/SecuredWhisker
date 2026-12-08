# user

Go (Gin) implementation of SecuredWhisker's `user` micro-service (formerly a
Symfony/PHP application, fully ported to Go). It exposes the JSON HTTP API
and the real-time WebSocket message relay consumed by the front-end, backed
by a PostgreSQL schema.

## Features

- **Routing**: `/`, `/ws`, `/api/publicKey`, `/api/user/...`,
  `/api/protected/...`, `/api/messages/...`, `/api/notification/...`,
  `/api/qrcodce/...`.
- **WebSocket message relay** (`internal/wsrelay`): `GET /ws?room=<id>`
  upgrades the connection and broadcasts every message sent in a room to
  every other client connected to that same room. Formerly provided by a
  standalone "message" micro-service, now merged into this service.
- **Authentication**: RS256 JWT bearer tokens (`internal/auth`), issued on
  `/api/user/login` and required on every `/api/protected`, `/api/messages`
  and `/api/qrcodce` route. The signing keypair is generated automatically
  on first boot (`config/jwt/{private,public}.pem`) if it doesn't exist yet.
- **Password hashing**: bcrypt (`internal/auth/password.go`).
- **RSA key exchange**: a separate service key pair is generated on first
  boot (`internal/cryptoutil`, `config/keys/`), encoded as PKCS8/PKIX-SPKI
  PEM to match the front-end's Web Crypto `RSA-OAEP`/SHA-256 implementation
  (`front/lib/Crypto/RsaLib.ts`). Used to decrypt the password submitted on
  subscribe/login.
- **Database**: GORM + PostgreSQL (`internal/database`, `internal/models`,
  `internal/repository`), auto-migrating the `user`, `friendship`,
  `message_register` and `user_notification_subscription` tables.
- **Caching**: a small in-memory TTL cache (`internal/cache`) for the public
  key response and the QR-code private-key transfer.
- **CORS**: regex-based origin matching driven by `CORS_ALLOW_ORIGIN`.
- **Logging**: structured logging via `logrus` (`internal/logging`,
  `internal/middleware`), JSON-formatted in `prod`, human readable
  otherwise; every request is logged with method/path/status/latency, and
  panics are recovered and logged instead of crashing the process.
- **Environment configuration**: `.env` loading via `godotenv`
  (`internal/config`), see `.env.example` for the full list of variables.
- **`server_time`**: every JSON response includes a `server_time` field
  (`internal/httpapi/json.go`).

## Running locally

```powershell
cp .env.example .env   # then edit DATABASE_URL, APP_SECRET, ...
go run .
```

The service generates its RSA (`config/keys/`) and JWT (`config/jwt/`) key
pairs on first boot, and auto-migrates the database schema on startup.

## Running with Docker

```powershell
docker build -t securedwhisker-user .
docker run --rm -p 8000:8000 --env-file .env -v ${PWD}/docker-keys:/app/config/keys -v ${PWD}/docker-jwt:/app/config/jwt securedwhisker-user
```

See the repository root `docker-compose.yml` / `docker-compose.dev.yml` for
the full stack (database, front-end, ...).

## Tests

```powershell
go test ./...
```
