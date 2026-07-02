import { QueryClientProvider } from '@tanstack/react-query'
import { createRootRouteWithContext, HeadContent, Scripts, useRouter } from '@tanstack/react-router'

import type { ReactNode } from 'react'

import type { RouterContext } from '../router'

const globalCss = `
  :root { color-scheme: light dark; }
  body {
    margin: 0;
    min-height: 100vh;
    display: grid;
    place-items: center;
    font-family: system-ui, sans-serif;
  }
  main { text-align: center; padding: 2rem; }
  code {
    background: color-mix(in srgb, currentColor 12%, transparent);
    padding: 0.15rem 0.4rem;
    border-radius: 4px;
  }
  button {
    padding: 0.5rem 1.25rem;
    border: 1px solid currentColor;
    border-radius: 6px;
    background: transparent;
    color: inherit;
    cursor: pointer;
  }
  button:disabled { opacity: 0.5; cursor: default; }
  .status { font-weight: 600; }
  .status.ok { color: #15803d; }
  .status.fail { color: #b91c1c; }
  .status.pending { opacity: 0.6; }
`

export const Route = createRootRouteWithContext<RouterContext>()({
  head: () => ({
    meta: [
      { charSet: 'utf-8' },
      { name: 'viewport', content: 'width=device-width, initial-scale=1' },
      { title: '[[ .ProjectTitle ]]' },
    ],
  }),
  shellComponent: RootDocument,
})

function RootDocument({ children }: { children: ReactNode }) {
  const router = useRouter()
  const { queryClient } = router.options.context as RouterContext

  return (
    <html lang="en">
      <head>
        <HeadContent />
        <style>{globalCss}</style>
      </head>
      <body>
        <QueryClientProvider client={queryClient}>
          {children}
          <Scripts />
        </QueryClientProvider>
      </body>
    </html>
  )
}
