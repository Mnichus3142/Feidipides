FROM golang:1.26-alpine AS build

WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/feidipides .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=build /out/feidipides /app/feidipides
COPY blacklist.json /app/blacklist.json

RUN mkdir -p /data

# APP_ENV=production disables reading any .env file inside the container.
ENV APP_ENV=production \
	GIN_MODE=release \
	PORT=8081 \
	DB_FILE=/data/logs.db \
	DOCKER_HOST=unix:///var/run/docker.sock \
	ALERT_MIN_LEVEL=error \
	ALERT_COOLDOWN=300

EXPOSE 8081

VOLUME ["/data"]

# Runs as root so the mounted Docker/Podman socket is readable.
ENTRYPOINT ["/app/feidipides"]
