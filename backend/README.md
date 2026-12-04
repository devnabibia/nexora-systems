# Nexora Go API

A small Go HTTP API that complements the SvelteKit company website.

## Endpoints

- `GET /healthz` — health check for the hosting platform.
- `GET /api/v1/services` — Nexora Systems service catalogue.
- `GET /api/v1/projects` — featured engineering projects.

## Run locally

From the repository root:

```bash
cd backend
go run ./cmd/api
```

The server listens on port `8080` by default. Set `PORT` to override it.

## Configuration

- `PORT`: HTTP listen port (default: `8080`).
- `CORS_ALLOWED_ORIGINS`: comma-separated browser origins allowed to call the API, for example `http://localhost:5173,https://your-site.example`. Avoid `*` in production.

## Test

```bash
cd backend
go test ./...
go vet ./...
```

The service uses only the Go standard library. It includes request timeouts, JSON logging, and graceful shutdown.
