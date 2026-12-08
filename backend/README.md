# Nabibia Systems Go API

Go HTTP API for the Nabibia Systems SvelteKit website.

## Endpoints

- `GET /healthz` — hosting health check.
- `GET /api/v1/services` — service catalogue.
- `GET /api/v1/projects` — featured projects.
- `POST /api/v1/contact` — validate and capture customer enquiries (5 attempts per client IP per 15-minute window; excess requests receive HTTP 429 and `Retry-After`).
- `GET /api/v1/admin/enquiries` — list enquiries (Bearer token required).
- `GET /api/v1/admin/enquiries?status=new` — filter by `new`, `in_progress`, or `closed`.
- `PATCH /api/v1/admin/enquiries/{id}` — update an enquiry status (Bearer token required).

## Run locally

From the repository root:

```bash
cd backend
go run ./cmd/api
```

The server listens on port `8080` by default. Set `PORT` to override it.

## Configuration

- `PORT`: HTTP listen port (default `8080`).
- `CORS_ALLOWED_ORIGINS`: comma-separated allowed browser origins. Avoid `*` in production.
- `DATABASE_URL`: PostgreSQL connection URL. When configured, the API creates the `nabibia_enquiries` table and persists enquiries.
- `ADMIN_API_TOKEN`: long random secret used as a Bearer token for admin endpoints. Keep it private and do not commit it.
- `RESEND_API_KEY`, `RESEND_FROM`, `CONTACT_TO`: optional email delivery settings. If email is unavailable but PostgreSQL is configured, the enquiry is still safely stored.

Lead management remains disabled until both `DATABASE_URL` and `ADMIN_API_TOKEN` are configured. The API exits on startup if a supplied database URL cannot be reached or migrated.

## Test

```bash
cd backend
go test ./...
go vet ./...
```

The API uses PostgreSQL through `lib/pq`, request timeouts, a PostgreSQL-backed shared contact rate limiter (with an in-memory fallback when persistence is unavailable), JSON logging, and graceful shutdown. The rate limiter uses the first valid IP in `X-Forwarded-For` when supplied by the hosting proxy; for multi-instance deployments, the production limit is stored in PostgreSQL and shared across API instances; expired entries are pruned during contact traffic. Admin access is protected with a constant-time Bearer token comparison, five failed attempts per client IP trigger a 15-minute temporary lockout (in-memory, per API instance), and admin responses carry no-store cache headers. The dashboard accepts the token in a password field, keeps it only in page memory, and clears it on sign-out or page close. The lockout is a defence-in-depth control, not a substitute for a strong randomly generated `ADMIN_API_TOKEN`; use an edge/WAF rule or shared datastore if running multiple API instances.


### Admin token security

Set `ADMIN_API_TOKEN` only in the Render API service's Environment settings. Use a cryptographically random secret with at least 32 bytes of entropy (for example, generate 32 random bytes and encode them as hex). The API logs a warning if the configured token is shorter than 32 bytes; it never logs the token itself. Rotate the token in Render and update any authorized admin clients together, because the old token stops working after the new deployment starts.
