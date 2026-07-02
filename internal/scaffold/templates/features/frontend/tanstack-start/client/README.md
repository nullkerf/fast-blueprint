# [[ .ProjectTitle ]] client

TanStack Start (SSR) + React 19 + TanStack Query app.

- Dev server: `[[ .Frontend.PackageManager ]] install && [[ .Frontend.PackageManager ]] run dev` → http://localhost:3000 (first run generates `src/routeTree.gen.ts`)
- API base URL: `VITE_API_PREFIX` env var (default `http://localhost:8000/api/v1`).
- Production: `[[ .Frontend.PackageManager ]] run build`, then `[[ .Frontend.PackageManager ]] run start` serves the SSR output on port 3000.
