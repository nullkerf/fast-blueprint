import { useQuery } from '@tanstack/react-query'
import { createFileRoute } from '@tanstack/react-router'

// Base URL of the backend API. Override at dev/build time with the
// VITE_API_PREFIX environment variable.
const API_PREFIX: string = import.meta.env.VITE_API_PREFIX ?? 'http://localhost:8000/api/v1'

interface HealthResponse {
  status: string
}

async function fetchHealth(): Promise<HealthResponse> {
  const response = await fetch(`${API_PREFIX}/health/`)
  if (!response.ok) {
    throw new Error(`Health check failed with HTTP ${response.status}`)
  }
  return (await response.json()) as HealthResponse
}

export const Route = createFileRoute('/')({
  component: Home,
})

function Home() {
  const { data, error, isPending, isFetching, refetch } = useQuery({
    queryKey: ['health'],
    queryFn: fetchHealth,
    retry: false,
  })

  return (
    <main>
      <h1>[[ .ProjectTitle ]]</h1>
      <p>
        Backend health check against <code>{API_PREFIX}/health/</code>
      </p>
      {isPending ? (
        <p className="status pending">Checking…</p>
      ) : error ? (
        <p className="status fail">API unreachable: {error.message}</p>
      ) : (
        <p className="status ok">API status: {data.status}</p>
      )}
      <button onClick={() => void refetch()} disabled={isFetching}>
        Re-check
      </button>
    </main>
  )
}
