import { test as base, expect } from '@playwright/test'

export { expect }

// Opens the gallery, or another address with `test.use({ start: '/blocklists' })`. A test that leaves an error in the
// console fails. An offence against the content security policy is one.
export const test = base.extend<{ start: string }>({
  start: ['/gallery/', { option: true }],
  page: async ({ page, start }, use) => {
    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(String(error)))
    page.on('console', (message) => {
      if (message.type() === 'error') errors.push(message.text())
    })
    await page.goto(start)
    await use(page)
    expect(errors).toEqual([])
  },
})

export const phone = { width: 390, height: 800 }
