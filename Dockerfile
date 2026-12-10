# Stage 1: Build Svelte 5 static assets
FROM node:22-alpine AS frontend
WORKDIR /app/web
RUN corepack enable && corepack prepare pnpm@12.28.0 --activate
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

# Stage 2: Build static Go binary with embedded frontend
FROM golang:1.26-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/embed.go ./web/embed.go
COPY --from=frontend /app/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /homedocs ./cmd/homedocs

# Stage 3: Minimal runtime image with TLS roots & timezones
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata su-exec sqlite \
  && addgroup -S -g 1000 homedocs \
  && adduser -S -u 1000 -G homedocs homedocs \
  && mkdir -p /data \
  && chown -R homedocs:homedocs /data

COPY --from=backend /homedocs /usr/local/bin/homedocs

WORKDIR /data
VOLUME ["/data"]
ENV HOMEDOCS_ADDR=:8080 \
    HOMEDOCS_DATA_DIR=/data

EXPOSE 8080
ENTRYPOINT ["sh", "-c", "mkdir -p \"${HOMEDOCS_DATA_DIR:-/data}\" && chown -R homedocs:homedocs \"${HOMEDOCS_DATA_DIR:-/data}\" && exec su-exec homedocs:homedocs /usr/local/bin/homedocs"]
