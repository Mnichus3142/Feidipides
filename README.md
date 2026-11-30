# Feidipides

Container log aggregator with SQLite storage, external alert intake, service↔container catalog, and optional Discord/Telegram notifications.

## Features

- Follows running Docker/Podman container logs
- Stores logs and external alerts in SQLite
- Normalizes container/service catalogs with manual many-to-one linking
- HTTP API + Swagger UI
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
| `DOCKER_HOST` | client default / `unix:///var/run/docker.sock` in image |

### Secrets (production)

`DISCORD_WEBHOOK_URL`, `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID` must **not** be stored on disk in production. Inject them at start so they live only in process memory:

```bash
read -s DISCORD_WEBHOOK_URL; echo
read -s TELEGRAM_BOT_TOKEN; echo
read -s TELEGRAM_CHAT_ID; echo
export DISCORD_WEBHOOK_URL TELEGRAM_BOT_TOKEN TELEGRAM_CHAT_ID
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

```bash
curl -s -X POST "http://localhost:8081/api/alerts" \
  -H "Content-Type: application/json" \
  -d '{"service":"billing-api","level":"error","message":"payment failed","timestamp":"2026-11-30T21:00:00Z"}'

curl -s "http://localhost:8081/api/logs?hostname=$(hostname)&limit=20"
curl -s "http://localhost:8081/api/logs?service=billing-api&limit=20"

curl -s -X POST "http://localhost:8081/api/service-containers" \
  -H "Content-Type: application/json" \
  -d '{"service_name":"billing-api","container_name":"noise"}'
```

## Run in production (containers)

Image/compose set `APP_ENV=production` → `.env` is ignored even if present on the host.

```bash
# optional overrides (otherwise image defaults apply)
export PORT=8081
export ALERT_MIN_LEVEL=error

# secrets for this shell session only
read -s DISCORD_WEBHOOK_URL; echo; export DISCORD_WEBHOOK_URL
read -s TELEGRAM_BOT_TOKEN; echo; export TELEGRAM_BOT_TOKEN
read -s TELEGRAM_CHAT_ID; echo; export TELEGRAM_CHAT_ID

# socket mount source
export DOCKER_SOCK=/var/run/docker.sock
# Podman rootless:
# export DOCKER_SOCK=/run/user/$(id -u)/podman/podman.sock

docker compose up --build -d
```

### Or with flags only

```bash
docker run --rm -d --name feidipides \
  -p 8081:8081 \
  -v feidipides-data:/data \
  -v "${DOCKER_SOCK:-/var/run/docker.sock}:/var/run/docker.sock:ro" \
  -e APP_ENV=production \
  -e DB_FILE=/data/logs.db \
  -e DOCKER_HOST=unix:///var/run/docker.sock \
  -e DISCORD_WEBHOOK_URL \
  -e TELEGRAM_BOT_TOKEN \
  -e TELEGRAM_CHAT_ID \
  feidipides:latest
```

(`-e NAME` copies the variable from your current shell into the container.)

Data persists in volume `feidipides-data`.

> Mounting the runtime socket gives Feidipides strong host access. Keep the API off public networks.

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
| GET | `/swagger/*` | Swagger UI |
| POST | `/api/alerts` | Ingest external service alert |
| GET | `/api/logs` | Query logs (`hostname`) or alerts (`service`) |
| GET | `/api/containers` | List known containers |
| GET | `/api/services` | List known services |
| CRUD | `/api/service-containers` | Manual service↔container links |
