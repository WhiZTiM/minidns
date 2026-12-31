import { defineConfig, devices } from '@playwright/test'

const port = process.env.TEST_PORT ?? '5310'
const url = `http://127.0.0.1:${port}/`
// Vite allows one preview for each mode, so with a mode for each port two test runs can overlap.
const options = `--config tests/gallery.vite.config.ts --mode test-${port}`

export default defineConfig({
  testDir: 'tests',
  outputDir: `test-results/runs-${port}`,
  fullyParallel: true,
  timeout: 10_000,
  expect: { timeout: 3_000 },
  reporter: 'list',
  use: { baseURL: url },
  projects: [
    { name: 'chromium', use: devices['Desktop Chrome'] },
    { name: 'webkit', use: devices['Desktop Safari'] },
    { name: 'firefox', use: devices['Desktop Firefox'] },
  ],
  webServer: {
    command: `npx vite build ${options} && npx vite preview ${options}`,
    url,
  },
})
