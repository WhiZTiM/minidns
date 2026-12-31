import { test as base, expect } from '@playwright/test'

export { expect }

// Opens the gallery, and fails a test that leaves an error in the console. An offence against the content
// security policy is one.
export const test = base.extend({
  page: async ({ page }, use) => {
    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(String(error)))
    page.on('console', (message) => {
      if (message.type() === 'error') errors.push(message.text())
    })
    await page.goto('')
    await use(page)
    expect(errors).toEqual([])
  },
})

export const phone = { width: 390, height: 800 }
