# Nexora Systems

Company website for Nexora Systems — Engineering What's Next.

## Stack
- SvelteKit
- Svelte 5
- TypeScript
- Vite

## Local development

```bash
npm install
npm run dev
```

## Production build

```bash
npm run check
npm run build
```

## Deployment
The project is ready to connect to Vercel. Import this repository and use the project root as the application root. Vercel should detect SvelteKit automatically.

## Contact
Email: nangendodennis@gmail.com

## Brand
Nexora Systems builds custom software, digital products, cloud solutions and technology systems.


## Go backend API

The repository also includes a Go HTTP API in `backend/`.

- `GET /healthz` — health check.
- `GET /api/v1/services` — company services.
- `GET /api/v1/projects` — featured projects.

Run it locally with:

```bash
cd backend
go run ./cmd/api
```

The API is configured for Render through the root `render.yaml` Blueprint. Set `CORS_ALLOWED_ORIGINS` to the deployed website origin before production use. See [backend/README.md](backend/README.md) for details.
