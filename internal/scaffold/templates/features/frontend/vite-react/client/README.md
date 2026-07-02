# [[ .ProjectTitle ]] client

Vite + React 19 + TanStack Query single-page app.

- Dev server: `[[ .Frontend.PackageManager ]] install && [[ .Frontend.PackageManager ]] run dev` → http://localhost:5173
- API base URL: `VITE_API_PREFIX` env var (default `http://localhost:8000/api/v1`).
- Production: `[[ .Frontend.PackageManager ]] run build` emits `dist/`, served by nginx via `Dockerfile.prod`.
