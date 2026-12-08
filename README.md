# Nabibia Systems

**Engineering What's Next.**

Nabibia Systems is a software engineering and technology company building dependable digital products, business platforms and cloud-ready systems.

## Technology

- **Frontend:** React 18, TypeScript, Vite
- **Backend:** Go 1.23, standard-library HTTP API
- **Database:** PostgreSQL
- **Delivery:** Docker, Render, Vercel and GitHub Actions

## Platform capabilities

- Responsive company website with services, product portfolio and technology pages.
- Project planner that helps prospective clients prepare a project brief.
- Contact form connected to the Go API.
- Protected enquiry workspace with status management, client directory, internal notes, reminders, search and CSV export.
- Health endpoint and JSON REST endpoints for services and projects.
- PostgreSQL-backed enquiry persistence, optional Resend email delivery, CORS controls, request validation and graceful shutdown.

## Routes

- `/` — company homepage
- `/technology` — engineering capabilities
- `/project-planner` — project discovery planner
- `/admin` — private enquiry management
- `/dashboard` — private business overview

The admin workspace requires a configured `ADMIN_API_TOKEN` and a working PostgreSQL database.

## Local development

Requirements: Node.js 20+ and Go 1.23+.

```bash
cp .env.example .env
npm install
npm run dev
```

In a second terminal:

```bash
cd backend
go run ./cmd/api
```

The frontend defaults to `http://localhost:8080` for the API. Set `VITE_API_BASE_URL` in `.env` when the API runs elsewhere.

## Validation

```bash
npm run check
npm run build
cd backend
go test ./...
go vet ./...
```

## Go API

- `GET /healthz`
- `GET /api/v1/services`
- `GET /api/v1/projects`
- `POST /api/v1/contact`
- `GET /api/v1/admin/enquiries` (Bearer token)
- `PATCH /api/v1/admin/enquiries/{id}` (Bearer token)
- `GET /api/v1/admin/enquiries/{id}/notes` (Bearer token)
- `POST /api/v1/admin/enquiries/{id}/notes` (Bearer token)
- `GET /api/v1/admin/enquiries/{id}/reminders` (Bearer token)
- `POST /api/v1/admin/enquiries/{id}/reminders` (Bearer token)
- `PATCH /api/v1/admin/enquiries/{id}/reminders/{reminderId}` (Bearer token)
- `POST /api/v1/admin/enquiries/{id}/convert` (Bearer token)
- `GET /api/v1/admin/clients` (Bearer token)

## Deployment

### Frontend — Vercel

Import this repository into Vercel, use the repository root, and set:

- `VITE_API_BASE_URL`: public HTTPS URL of the Go API.

Build command: `npm run build`; output directory: `dist`.

### Backend — Render

The root `render.yaml` defines the Go API service. Configure these environment variables in Render:

- `CORS_ALLOWED_ORIGINS`: exact frontend origins, comma-separated.
- `DATABASE_URL`: PostgreSQL connection URL.
- `ADMIN_API_TOKEN`: long, random secret.
- `RESEND_API_KEY`, `RESEND_FROM`, `CONTACT_TO`: optional email delivery settings.

Never commit production secrets. Use HTTPS and exact CORS origins in production.

## Contact

Email: nangendodennis@gmail.com

GitHub: https://github.com/devnabibia

Medium: https://medium.com/@devnabibia
