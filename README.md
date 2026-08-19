# Ecology Observation Hub

Ecology Observation Hub is a small Go HTTP service for research teams that coordinate observation protocols, field sites, survey sessions, and measured values. It uses an in-memory repository so a new process starts with a reproducible forest protocol and site.

## Layout

- `cmd/server`: starts the HTTP server on `127.0.0.1:18091`.
- `internal/model`: domain entities and state transitions.
- `internal/catalog`: concurrency-safe in-memory persistence.
- `internal/service`: application workflows and quality rules.
- `internal/httpapi`: JSON request and response handlers.

## Run

```bash
go run ./cmd/server
```

The service exposes `GET /health`, `POST /protocols`, `POST /sites`, `POST /surveys`, survey observation routes, and `GET /overview`.

## Build and test

```bash
go build ./...
go test ./...
```

No environment variables are required. The server listens on port `18091`.
