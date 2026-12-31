import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig, mergeConfig } from 'vite'
import { serveApiDescription } from '../serveApiDescription.ts'
import base from '../vite.config'

// Builds and serves the UI and the gallery for the tests, with the content security policy of the product. It has its
// own cache, so that it can run beside `npm run dev`, and each port has its own folder, so that two can run at once.
const port = Number(process.env.TEST_PORT ?? 5310)
const address = { host: '127.0.0.1', port, strictPort: true }

export default defineConfig({
  plugins: [svelte(), serveApiDescription()],
  cacheDir: 'node_modules/.vite-gallery',
  build: {
    outDir: `test-results/build-${port}`,
    emptyOutDir: true,
    rolldownOptions: { input: ['index.html', 'gallery/index.html'] },
  },
  preview: mergeConfig(base.preview!, address),
})
