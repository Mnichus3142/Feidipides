# Feidipides

Container log aggregator with SQLite storage, external alert intake, service↔container catalog, and optional Discord/Telegram notifications.

## Features

- Follows running Docker/Podman container logs
- Stores logs and external alerts in SQLite
- Normalizes container/service catalogs with manual many-to-one linking
- HTTP API. Swagger UI is registered only when `APP_ENV` is not `production`
- Bearer token on `/api` when `API_TOKEN` is set (required in production)
- Optional Discord webhook / Telegram bot alerts for `error+` events

## Requirements

- Go 1.26+
- Docker **or** Podman (API socket)
- Optional: Discord webhook, Telegram bot

## Configuration model

| Mode | How config is loaded |
|---|---|
| **Development** (`APP_ENV` unset / not `production`) | Reads `.env` (full file, including secrets). Missing keys fall back to built-in defaults. |
| **Production** (`APP_ENV=production`, set in the image/compose) | **Never** reads `.env`. Uses built-in defaults, overridable via process env / `docker run -e` / compose `${VAR}`. |

### Defaults (overridable)

| Variable | Default |
|---|---|
| `PORT` | `8081` |
| `GIN_MODE` | `debug` (dev) / `release` (production) |
| `DB_FILE` | `./logs.db` (dev) / `/data/logs.db` (image) |
| `ALERT_MIN_LEVEL` | `error` |
| `ALERT_COOLDOWN` | `300` (seconds) |
| `DOCKER_HOST` | local socket in development. Compose sets `tcp://socket-proxy:2375` |
| `API_TOKEN` | empty in development (API open). **Required** in production |
| `TRUSTED_PROXIES` | empty. Client IP is the TCP peer. Set a comma-separated list of IPs or CIDRs to trust `X-Forwarded-For` |

`GET /api/logs` accepts `limit` from 1 to 200.

### Secrets (production)

`API_TOKEN` is required when `APP_ENV=production`. The process exits if it is missing. `DISCORD_WEBHOOK_URL`, `TELEGRAM_BOT_TOKEN`, and `TELEGRAM_CHAT_ID` must **not** be stored on disk in production. Inject them at start so they live only in process memory:

```bash
read -s API_TOKEN; echo
read -s DISCORD_WEBHOOK_URL; echo
read -s TELEGRAM_BOT_TOKEN; echo
read -s TELEGRAM_CHAT_ID; echo
export API_TOKEN DISCORD_WEBHOOK_URL TELEGRAM_BOT_TOKEN TELEGRAM_CHAT_ID
```

## Quick start (development)

```bash
cp .env.example .env
# put local secrets and DOCKER_HOST in .env — this file is for development only

# Podman rootless:
# systemctl --user start podman.socket

go run .
```

Open:

- API health: `http://localhost:8081/health`
- Swagger: `http://localhost:8081/swagger/index.html`

### Useful curls

Development ignores `Authorization` when `API_TOKEN` is empty. Set the token and send it when you want to exercise the same check production uses:

```bash
curl -s -X POST "http://localhost:8081/api/alerts" \
  -H "Authorization: Bearer ${API_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"service":"billing-api","level":"error","message":"payment failed","timestamp":"2026-11-30T21:00:00Z"}'

curl -s -H "Authorization: Bearer ${API_TOKEN}" \
  "http://localhost:8081/api/logs?hostname=$(hostname)&limit=20"
curl -s -H "Authorization: Bearer ${API_TOKEN}" \
  "http://localhost:8081/api/logs?service=billing-api&limit=20"

curl -s -X POST "http://localhost:8081/api/service-containers" \
  -H "Authorization: Bearer ${API_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"service_name":"billing-api","container_name":"noise"}'
```

## Run in production (containers)

Image/compose set `APP_ENV=production` → `.env` is ignored even if present on the host. Compose starts two services:

- `socket-proxy` (HAProxy) is the only container with the Docker/Podman socket. It allows `GET`/`HEAD` for ping, version, the container list, and container logs. Every other API call gets `403`. The proxy port is not published. It sits on an internal network.
- `feidipides` runs as uid `65532`, has no socket mount, and uses `DOCKER_HOST=tcp://socket-proxy:2375`. It also joins a network with outbound access for Discord and Telegram.

```bash
# optional overrides (otherwise image defaults apply)
export PORT=8081
export ALERT_MIN_LEVEL=error

# secrets for this shell session only
read -s API_TOKEN; echo; export API_TOKEN
read -s DISCORD_WEBHOOK_URL; echo; export DISCORD_WEBHOOK_URL
read -s TELEGRAM_BOT_TOKEN; echo; export TELEGRAM_BOT_TOKEN
read -s TELEGRAM_CHAT_ID; echo; export TELEGRAM_CHAT_ID

# socket mount source for the proxy
export DOCKER_SOCK=/var/run/docker.sock
# Podman rootless:
# export DOCKER_SOCK=/run/user/$(id -u)/podman/podman.sock

# optional, only when a reverse proxy sits in front of the API
# export TRUSTED_PROXIES=172.16.0.0/12

docker compose up --build -d
```

(`API_TOKEN` and the webhook variables are read from the shell by Compose.)

Data persists in volume `feidipides-data`.

Call the API with the bearer token:

```bash
curl -s -H "Authorization: Bearer ${API_TOKEN}" \
  "http://localhost:8081/api/logs?hostname=$(hostname)&limit=20"
```

Swagger is not served in this mode. `/health` stays open.

### Discord / Telegram setup

- **Discord:** channel → Integrations → Webhooks → copy URL → export as `DISCORD_WEBHOOK_URL`
- **Telegram:** BotFather token + `chat_id` from `getUpdates` → export `TELEGRAM_BOT_TOKEN` / `TELEGRAM_CHAT_ID`

## Development

```bash
go test ./...

go run github.com/swaggo/swag/cmd/swag@latest init -g main.go -o docs --parseDependency --parseInternal
```

## API overview

| Method | Path | Purpose |
|---|---|---|
| GET | `/health` | Liveness |
| GET | `/swagger/*` | Swagger UI (development only) |
| POST | `/api/alerts` | Ingest external service alert |
| GET | `/api/logs` | Query logs (`hostname`) or alerts (`service`) |
| GET | `/api/containers` | List known containers |
| GET | `/api/services` | List known services |
| CRUD | `/api/service-containers` | Manual service↔container links |
