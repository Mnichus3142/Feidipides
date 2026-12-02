# Feidipides — API curl wiki

Base URL: `http://localhost:8081` (Compose maps host `PORT`; inside the container the app always listens on `8081`).

Every path under `/api` requires a token when `API_TOKEN` is set (always in production):

```bash
export API_TOKEN='...'   # from .env
export BASE='http://localhost:8081'
export AUTH="Authorization: Bearer ${API_TOKEN}"
```

In development, if `API_TOKEN` is empty, the header can be omitted.

Body limit on `/api`: **256 KiB**.

Log/alert levels: `debug` · `info` · `warn` · `error` · `fatal`  
(parser synonyms: `err`→error, `warning`→warn, `trace`→debug, `panic`/`critical`→fatal).

---

## Public (no token)

### `GET /` — plaintext status

Confirms the service is up and lists useful paths.

```bash
curl -s "$BASE/"
```

Response (`200`, `text/plain`):

```text
Feidipides is running.
Health: /health
API: /api (requires Authorization: Bearer token)
```

---

### `GET /health` — liveness

Empty body; HTTP status only. Used by healthchecks / Compose.

```bash
curl -s -o /dev/null -w "%{http_code}\n" "$BASE/health"
# 200
```

---

### `GET /swagger/*` — Swagger UI (non-production only)

Available when `APP_ENV` is not `production` (e.g. `go run .`). Disabled in the Compose image.

```bash
# browser
xdg-open "$BASE/swagger/index.html"
```

---

## Alerts

### `POST /api/alerts` — ingest an external alert

Stores an alert under a service name. May trigger Discord/Telegram when the level is ≥ `ALERT_MIN_LEVEL` and cooldown allows it.

| JSON field    | Required | Description |
|---------------|----------|-------------|
| `service`     | yes      | service name (trimmed) |
| `message`     | yes      | alert text |
| `level`       | no       | if empty → inferred from `message` |
| `timestamp`   | no       | RFC3339 / RFC3339Nano; empty → `now` UTC |

```bash
curl -s -X POST "$BASE/api/alerts" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d '{
    "service": "billing-api",
    "level": "error",
    "message": "payment failed",
    "timestamp": "2026-11-30T21:00:00Z"
  }'
```

Without an explicit level (parser reads it from the message):

```bash
curl -s -X POST "$BASE/api/alerts" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d '{"service":"billing-api","message":"ERROR timeout talking to postgres"}'
```

**200**

```json
{"status":"Alert saved"}
```

**400** — missing `service`/`message`, bad JSON, invalid timestamp  
**500** — SQLite write failure

---

## Live WebSocket streams

REST stays for history and curl. WebSockets push **new** events only (no backlog on connect).
Load history with `GET /api/logs`, then open a socket for live updates.

Auth (same `API_TOKEN` as REST):

- query: `?token=<API_TOKEN>` (browsers)
- or header: `Authorization: Bearer <API_TOKEN>` (CLI / websocat)

When `API_TOKEN` is empty in development, the socket is open (same as REST).

### `GET /api/ws/logs` — live container logs

| Query      | Required | Description |
|------------|----------|-------------|
| `hostname` | yes      | host to follow |
| `level`    | no       | exact level filter |
| `token`    | if set   | API token |

Each message is one JSON `LogRow` with `container_name`.

```bash
# websocat (example)
websocat "ws://localhost:8081/api/ws/logs?hostname=$(hostname)&token=${API_TOKEN}"
```

```ts
const ws = new WebSocket(
  `ws://localhost:8081/api/ws/logs?hostname=${host}&token=${token}`
);
ws.onmessage = (e) => console.log(JSON.parse(e.data));
```

### `GET /api/ws/alerts` — live service alerts

| Query     | Required | Description |
|-----------|----------|-------------|
| `service` | yes      | service name to follow |
| `level`   | no       | exact level filter |
| `token`   | if set   | API token |

Each message is one JSON `LogRow` with `service`.

```bash
websocat "ws://localhost:8081/api/ws/alerts?service=billing-api&token=${API_TOKEN}"
```

Events are published **after** a successful SQLite insert (collector log or `POST /api/alerts`).

**400** before upgrade — missing `hostname` / `service`  
**401** — bad/missing token when `API_TOKEN` is set

---

## Logs / reading alerts

### `GET /api/logs` — query

You must pass **`hostname`** (container logs for that host) **or** **`service`** (external alerts for that service).

| Query      | Default | Description |
|------------|---------|-------------|
| `hostname` | —       | container logs for this host |
| `service`  | —       | alerts for this service |
| `level`    | —       | level filter |
| `limit`    | `50`    | `1`…`200` |
| `since`    | —       | RFC3339 lower time bound |
| `until`    | —       | RFC3339 upper time bound |

Container logs for the current host:

```bash
curl -s -H "$AUTH" \
  "$BASE/api/logs?hostname=$(hostname)&limit=20"
```

Alerts for a service:

```bash
curl -s -H "$AUTH" \
  "$BASE/api/logs?service=billing-api&limit=20"
```

Level filter + time window:

```bash
curl -s -H "$AUTH" \
  "$BASE/api/logs?service=billing-api&level=error&limit=50&since=2026-11-30T00:00:00Z&until=2026-12-01T00:00:00Z"
```

**200** — array of `LogRow`:

```json
[
  {
    "timestamp": "2026-11-30T21:00:00Z",
    "container_name": "noise",
    "level": "error",
    "message": "…"
  }
]
```

When querying by `service`, the row uses `service` instead of `container_name`.

**400** — neither `hostname` nor `service`, bad `limit`, bad query  
**500** — read failure

---

## Catalog

### `GET /api/containers` — known containers

Containers the collector has already seen / stored.

```bash
curl -s -H "$AUTH" "$BASE/api/containers"
```

**200**

```json
[
  {"id": 1, "name": "noise", "runtime_id": "abc123…"}
]
```

---

### `GET /api/services` — known services

Services appear after alerts, or after linking (name resolution requires the service to already exist).

```bash
curl -s -H "$AUTH" "$BASE/api/services"
```

**200**

```json
[
  {"id": 1, "name": "billing-api"}
]
```

---

## Service ↔ container links

Many-to-one: many services may point at one container.  
In the body pass **ID or name** on each side (`service_id` **or** `service_name`, and `container_id` **or** `container_name`). Names must already exist in the catalog.

### `GET /api/service-containers` — list links

```bash
curl -s -H "$AUTH" "$BASE/api/service-containers"
```

**200**

```json
[
  {
    "id": 1,
    "service_id": 1,
    "service_name": "billing-api",
    "container_id": 1,
    "container_name": "noise"
  }
]
```

---

### `GET /api/service-containers/:id` — one link

```bash
curl -s -H "$AUTH" "$BASE/api/service-containers/1"
```

**200** — object as above  
**400** — invalid `id`  
**404** — link not found

---

### `POST /api/service-containers` — create link

By names:

```bash
curl -s -X POST "$BASE/api/service-containers" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d '{"service_name":"billing-api","container_name":"noise"}'
```

By IDs:

```bash
curl -s -X POST "$BASE/api/service-containers" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d '{"service_id":1,"container_id":1}'
```

Mixing sides also works (`service_id` + `container_name`, etc.).

**201** — created link  
**400** — missing side / service or container not found / bad JSON  
**409** — link already exists  
**500** — DB error

---

### `PUT /api/service-containers/:id` — update link

Replaces both sides of the link (same body shape as POST).

```bash
curl -s -X PUT "$BASE/api/service-containers/1" \
  -H "$AUTH" \
  -H "Content-Type: application/json" \
  -d '{"service_name":"billing-api","container_name":"noise"}'
```

**200** — updated link  
**400** / **404** / **409** / **500** — as above

---

### `DELETE /api/service-containers/:id` — delete link

```bash
curl -s -o /dev/null -w "%{http_code}\n" -X DELETE \
  -H "$AUTH" \
  "$BASE/api/service-containers/1"
# 204
```

**204** — deleted (empty body)  
**400** — invalid `id`  
**404** — link not found

---

## Typical flow

```bash
export BASE='http://localhost:8081'
export AUTH="Authorization: Bearer ${API_TOKEN}"

# 1) health
curl -s -o /dev/null -w "%{http_code}\n" "$BASE/health"

# 2) ingest alert (creates/updates the service in the catalog)
curl -s -X POST "$BASE/api/alerts" \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"service":"billing-api","level":"error","message":"payment failed"}'

# 3) inspect catalogs
curl -s -H "$AUTH" "$BASE/api/services"
curl -s -H "$AUTH" "$BASE/api/containers"

# 4) link service to container (use a name from the list above)
curl -s -X POST "$BASE/api/service-containers" \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"service_name":"billing-api","container_name":"CONTAINER_NAME"}'

# 5) read
curl -s -H "$AUTH" "$BASE/api/logs?service=billing-api&limit=20"
curl -s -H "$AUTH" "$BASE/api/logs?hostname=$(hostname)&level=error&limit=50"
```

---

## Auth / limit status codes

| Code | When |
|------|------|
| `401` | missing / wrong `Authorization: Bearer …` while `API_TOKEN` is set |
| `413` | body > 256 KiB |
| `400` | payload / query validation |
| `404` | resource missing |
| `409` | unique link conflict |
| `500` | internal / SQLite error |
