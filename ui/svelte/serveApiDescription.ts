import { readFileSync } from 'node:fs'
import type { Connect, Plugin } from 'vite'

const description = new URL('../../app/api/openapi.gen.json', import.meta.url)
const notFound = '{"error":{"code":"not_found","message":"There is no such API path.","retryable":false}}'

// Answers /api/ in `npm run dev`, `npm run preview` and the tests as the server does, so that the page about the API
// works without one. Nothing of it is in the build.
const answer: Connect.NextHandleFunction = (request, response, next) => {
  const path = request.url?.split('?')[0] ?? ''
  if (!path.startsWith('/api/')) return next()
  const isDescription = path === '/api/v1/openapi.json' && (request.method === 'GET' || request.method === 'HEAD')
  response.writeHead(isDescription ? 200 : 404, { 'Content-Type': 'application/json' })
  response.end(isDescription ? readFileSync(description) : notFound)
}

export function serveApiDescription(): Plugin {
  return {
    name: 'serve-api-description',
    configureServer: (server) => void server.middlewares.use(answer),
    configurePreviewServer: (server) => void server.middlewares.use(answer),
  }
}
