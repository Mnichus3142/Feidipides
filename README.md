# Feidipides

Container log aggregator with SQLite storage, external alert intake, service↔container catalog, and optional Discord/Telegram notifications.

## Run with Docker Compose

Docker is enough. From this directory:

```bash
cp .env.example .env
# set API_TOKEN in .env — the container exits if it is empty
docker compose pull
docker compose up -d
```

Open:

- http://localhost:8081 — short page that the service is running
- http://localhost:8081/health

`/api` expects the header `Authorization: Bearer <API_TOKEN>`.

If the image is not on GHCR yet, build it from this repo:

```bash
docker compose up --build -d
```

Compose reads `.env` and passes the values into the container. The process inside does not open that file. The same variables can be exported in the shell instead of stored in `.env`.

`PORT` in `.env` is the port on your machine (default `8081`). Inside the container the app always listens on `8081`.

Data persists in the volume `feidipides-data`.

Compose starts two services:

- `socket-proxy` (HAProxy) is the only container with the Docker/Podman socket. It allows `GET`/`HEAD` for ping, version, the container list, and container logs. Every other API call gets `403`. The proxy port is not published. It sits on an internal network.
- `feidipides` runs as uid `65532`, has no socket mount, and uses `DOCKER_HOST=tcp://socket-proxy:2375`. It also joins a network with outbound access for Discord and Telegram.

Swagger is not served in this mode.

Podman rootless: uncomment `DOCKER_SOCK` in `.env` (see `.env.example`).

### Discord / Telegram

- **Discord:** channel → Integrations → Webhooks → copy URL → set `DISCORD_WEBHOOK_URL` in `.env`
- **Telegram:** BotFather token + `chat_id` from `getUpdates` → set `TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID` in `.env`

## Features

- Follows running Docker/Podman container logs
- Stores logs and external alerts in SQLite
- Normalizes container/service catalogs with manual many-to-one linking
- HTTP API. Swagger UI is registered only when `APP_ENV` is not `production`
- Live WebSocket streams for container logs and service alerts (`/api/ws/logs`, `/api/ws/alerts`); history stays on REST
- Bearer token on `/api` when `API_TOKEN` is set (required in production); WebSockets also accept `?token=`
- Optional Discord webhook / Telegram bot alerts for `error+` events

## Requirements

- Docker or Podman (API socket), to run with Compose
- Go 1.26+, to run from source or run tests
- Optional: Discord webhook, Telegram bot

## Configuration model

| Mode | How config is loaded |
|---|---|
| **Development** (`APP_ENV` unset / not `production`) | Reads `.env` (full file, including secrets). Missing keys fall back to built-in defaults. |
| **Production** (`APP_ENV=production`, set in the image/compose) | The process does not open `.env`. Compose substitutes `${VAR}` from the project `.env` or the shell into the container environment. |

### Defaults (overridable)

| Variable | Default |
|---|---|
| `PORT` | `8081` (with Compose, this is the host port; the container listens on `8081`) |
| `GIN_MODE` | `debug` (dev) / `release` (production) |
| `DB_FILE` | `./logs.db` (dev) / `/data/logs.db` (image) |
| `ALERT_MIN_LEVEL` | `error` |
| `ALERT_COOLDOWN` | `300` (seconds) |
| `DOCKER_HOST` | local socket in development. Compose sets `tcp://socket-proxy:2375` |
| `API_TOKEN` | empty in development (API open). **Required** in production |
| `TRUSTED_PROXIES` | empty. Client IP is the TCP peer. Set a comma-separated list of IPs or CIDRs to trust `X-Forwarded-For` |

`GET /api/logs` accepts `limit` from 1 to 200.

`API_TOKEN` is required when `APP_ENV=production`. The process exits if it is missing. Put it in `.env`, or export it in the shell before `docker compose up`. Discord and Telegram settings are optional and use the same two places.

## Quick start (development)

```bash
cp .env.example .env
# the "go run only" section of .env sets the socket, database path, and Gin mode

# Podman rootless:
# systemctl --user start podman.socket

go run .
```

Open:

- http://localhost:8081
- API health: `http://localhost:8081/health`
- Swagger: `http://localhost:8081/swagger/index.html`

### Useful curls

Full curl cookbook (params, bodies, status codes, typical flow): **[wiki/API.md](wiki/API.md)**.

Development ignores `Authorization` when `API_TOKEN` is empty. Set the token and send it when you want to exercise the same check production uses:

```bash
curl -s -X POST "http://localhost:8081/api/alerts" \
  -H "Authorization: Bearer ${API_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"service":"billing-api","level":"error","message":"payment failed","timestamp":"2026-11-30T21:00:00Z"}'

curl -s -H "Authorization: Bearer ${API_TOKEN}" \
  "http://localhost:8081/api/logs?hostname=$(hostname)&limit=20"
```

## Development

```bash
go test ./...

go run github.com/swaggo/swag/cmd/swag@latest init -g main.go -o docs --parseDependency --parseInternal
```

## API overview

Curl cookbook with request/response details: **[wiki/API.md](wiki/API.md)**.

| Method | Path | Purpose |
|---|---|---|
| GET | `/` | Short page that the service is running |
| GET | `/health` | Liveness |
| GET | `/swagger/*` | Swagger UI (development only) |
| POST | `/api/alerts` | Ingest external service alert |
| GET | `/api/logs` | Query logs (`hostname`) or alerts (`service`) |
| GET | `/api/ws/logs` | Live container log stream (WebSocket; `?hostname=` + `?token=` or Bearer) |
| GET | `/api/ws/alerts` | Live service alert stream (WebSocket; `?service=` + `?token=` or Bearer) |
| GET | `/api/containers` | List known containers |
| GET | `/api/services` | List known services |
| CRUD | `/api/service-containers` | Manual service↔container links |

WebSockets are live-only; use `GET /api/logs` for history. Details: [wiki/API.md](wiki/API.md).
