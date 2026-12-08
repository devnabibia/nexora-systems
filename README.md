# Nabibia Systems

Nabibia Systems is a technology company website and private enquiry workspace. The platform showcases software engineering services and selected products, captures customer enquiries, and provides a protected lead-management dashboard.

## Technology

- **Frontend:** SvelteKit, Svelte 5, React 18, TypeScript, Vite
- **Frontend services offered:** React, TypeScript, JavaScript, SvelteKit, HTML and CSS
- **Backend:** Go HTTP API
- **Data:** PostgreSQL
- **Delivery:** Render, Vercel, GitHub Actions

React and TypeScript are part of Nabibia's client-facing engineering capabilities. The current website application itself is built with SvelteKit and TypeScript.

## Features

- Responsive company website, services and featured product portfolio.
- Technology page describing frontend, backend and infrastructure capabilities.
- React + TypeScript project planner for preparing an initial project brief, with scope, budget and timeline selections.
- Contact form backed by the Go API.
- Private admin enquiry manager with status updates, persistent internal follow-up notes and due-date reminders.
- Client directory with one-click enquiry-to-client conversion and enquiry counts.
- Per-enquiry note history for recording calls, customer updates and next steps.
- Follow-up reminders with due dates, overdue highlighting and completion tracking.
- Workspace overview with live enquiry KPIs, status breakdown, search, filtering and CSV export.
- PostgreSQL enquiry persistence and optional Resend email delivery.
- Bearer-token protected admin endpoints, request validation, CORS configuration, health checks and graceful shutdown.

## Routes

- `/` — public company website
- `/technology` — engineering technology stack
- `/project-planner` — interactive project discovery brief (React + TypeScript)
- `/admin` — enquiry management
- `/dashboard` — private business overview

The dashboard and admin page require a configured admin token and a working PostgreSQL-backed API. Dashboard metrics reflect the latest 50 enquiries returned by the API, not lifetime business totals.

## Local development

```bash
npm install
npm run dev
```

## Validation

```bash
npm run check
npm run build
cd backend && go test ./... && go vet ./...
```

## Go API

- `GET /healthz`
- `GET /api/v1/services`
- `GET /api/v1/projects`
- `POST /api/v1/contact`
- `GET /api/v1/admin/enquiries` (Bearer token)
- `PATCH /api/v1/admin/enquiries/{id}` (Bearer token)
- `GET /api/v1/admin/enquiries/{id}/notes` (Bearer token)
- `POST /api/v1/admin/enquiries/{id}/notes` (Bearer token; JSON body: `{ "note": "..." }`)
- `GET /api/v1/admin/enquiries/{id}/reminders` (Bearer token)
- `POST /api/v1/admin/enquiries/{id}/reminders` (Bearer token; JSON body: `{ "title": "Send proposal", "dueAt": "2026-12-08T09:00:00Z" }`)
- `PATCH /api/v1/admin/enquiries/{id}/reminders/{reminderId}` (Bearer token; JSON body: `{ "completed": true }`)
- `POST /api/v1/admin/enquiries/{id}/convert` (Bearer token; creates or reuses a client by email)
- `GET /api/v1/admin/clients` (Bearer token; lists client records with enquiry counts)

Run locally:

```bash
cd backend
go run ./cmd/api
```

## Deployment

### Frontend
Import the repository into Vercel with the repository root as the project root. Vercel should detect SvelteKit.

### Backend
The root `render.yaml` configures the Go API for Render. Configure the following environment variables in Render:

- `CORS_ALLOWED_ORIGINS`: exact production frontend origin(s), comma-separated.
- `DATABASE_URL`: PostgreSQL connection URL.
- `ADMIN_API_TOKEN`: long, random secret.
- `RESEND_API_KEY`, `RESEND_FROM`, `CONTACT_TO`: optional email delivery settings.

Do not commit production secrets. Avoid wildcard CORS in production. The admin token is held in browser memory and should only be entered over HTTPS.

## Contact

Email: nangendodennis@gmail.com

## Brand

**Nabibia Systems — Engineering what's next.** We build custom software, digital products, cloud solutions and technology systems.
