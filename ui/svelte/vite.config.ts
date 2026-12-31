import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

const address = { host: '127.0.0.1', port: 5301, strictPort: true }

export default defineConfig({
  plugins: [svelte()],
  build: {
    sourcemap: false,
    // One file for all pages, 177 kB when it is sent. Loading pages in parts would give each of them one more state.
    chunkSizeWarningLimit: 700,
  },
  server: address,
  preview: {
    ...address,
    headers: {
      'Content-Security-Policy':
        "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'",
    },
  },
})
