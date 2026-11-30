FROM golang:1.26-alpine AS build

WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/feidipides .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
	&& addgroup -g 65532 -S feidipides \
	&& adduser -S -D -H -u 65532 -G feidipides feidipides

WORKDIR /app

COPY --from=build /out/feidipides /app/feidipides
COPY blacklist.json /app/blacklist.json

RUN mkdir -p /data \
	&& chown feidipides:feidipides /data \
	&& chmod 755 /app/feidipides \
	&& chmod 644 /app/blacklist.json

# APP_ENV=production disables reading any .env file inside the container.
# The runtime socket is reached through the compose proxy (DOCKER_HOST), not mounted here.
ENV APP_ENV=production \
	GIN_MODE=release \
	PORT=8081 \
	DB_FILE=/data/logs.db \
	ALERT_MIN_LEVEL=error \
	ALERT_COOLDOWN=300

EXPOSE 8081

VOLUME ["/data"]

USER feidipides

ENTRYPOINT ["/app/feidipides"]
