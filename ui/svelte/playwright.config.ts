import { defineConfig, devices } from '@playwright/test'

const url = 'http://127.0.0.1:5310/gallery/'

export default defineConfig({
  testDir: 'tests',
  outputDir: 'test-results/runs',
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
    command:
      'npx vite build --config tests/gallery.vite.config.ts && npx vite preview --config tests/gallery.vite.config.ts',
    url,
  },
})
