import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// The API base URL is read from VITE_API_PREFIX at dev/build time
// (see src/App.tsx) — no dev-server proxy needed: the backend already
// allows http://localhost:5173 in its CORS ALLOWED_ORIGINS.
export default defineConfig({
  plugins: [react()],
})
