import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

const strictPolicy = "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'"
// Only for `npm run preview:relaxed`: lets the style tags of Emotion through.
const relaxedPolicy = `${strictPolicy}; style-src 'self' 'unsafe-inline'`

const address = { host: '127.0.0.1', port: 5302, strictPort: true }

export default defineConfig(({ mode }) => ({
  plugins: [react()],
  build: { sourcemap: false },
  server: address,
  preview: {
    ...address,
    headers: {
      'Content-Security-Policy': mode === 'relaxed-csp' ? relaxedPolicy : strictPolicy,
    },
  },
}))
