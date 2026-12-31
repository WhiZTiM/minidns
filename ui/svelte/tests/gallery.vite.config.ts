import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig, mergeConfig } from 'vite'
import base from '../vite.config'

// Builds and serves the gallery for the tests, with the content security policy of the product. It has its own
// cache, so that it can run beside `npm run dev`.
const address = { host: '127.0.0.1', port: 5310, strictPort: true }

export default defineConfig({
  plugins: [svelte()],
  cacheDir: 'node_modules/.vite-gallery',
  build: { outDir: 'test-results/gallery', emptyOutDir: true, rolldownOptions: { input: 'gallery/index.html' } },
  preview: mergeConfig(base.preview!, address),
})
