import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

const address = { host: '127.0.0.1', port: 5301, strictPort: true }

export default defineConfig({
  plugins: [svelte()],
  build: { sourcemap: false },
  server: address,
  preview: {
    ...address,
    headers: {
      'Content-Security-Policy':
        "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'",
    },
  },
})
