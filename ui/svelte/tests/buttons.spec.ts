import type { Locator } from '@playwright/test'
import { expect, test } from './fixtures'

// The contrast between the words of a button and what is behind them.
function measureContrast(button: Locator) {
  return button.evaluate((element) => {
    const { color, backgroundColor } = getComputedStyle(element)
    const [dark, light] = [color, backgroundColor]
      .map((value) => {
        const [red, green, blue] = value.match(/[\d.]+/g)!.map((part) => {
          const share = Number(part) / 255
          return share <= 0.04045 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4
        })
        return 0.2126 * red + 0.7152 * green + 0.0722 * blue
      })
      .sort((a, b) => a - b)
    return (light + 0.05) / (dark + 0.05)
  })
}

for (const colorScheme of ['light', 'dark'] as const) {
  test(`the words on a coloured button can be read, ${colorScheme}`, async ({ page }) => {
    await page.emulateMedia({ colorScheme })
    for (const name of ['Delete group', 'Pause ad blocking?', 'Resume ad blocking']) {
      const buttons = page.getByRole('region', { name: 'Button', exact: true }).getByRole('button', { name })
      await expect(buttons.first()).toBeVisible()
      for (const button of await buttons.and(page.locator(':not([aria-disabled])')).all()) {
        expect(await measureContrast(button)).toBeGreaterThan(4.5)
        await button.hover()
        expect(await measureContrast(button)).toBeGreaterThan(4.5)
      }
    }
  })
}

test.describe('in the UI', () => {
  test.use({ start: '/allowed-names' })

  test('only what has no Undo is red', async ({ page }) => {
    const readColor = (button: Locator) => button.evaluate((element) => getComputedStyle(element).color)
    await page.getByRole('link', { name: 'cdn.example.net' }).click()
    const cancel = page.getByRole('button', { name: 'Cancel' })
    const plain = await readColor(cancel)
    expect(await readColor(page.getByRole('button', { name: 'Remove name' }))).toBe(plain)
    await page.goto('/blocklists')
    await page.getByRole('link', { name: 'Trackers' }).click()
    expect(await readColor(cancel)).toBe(plain)
    expect(await readColor(page.getByRole('button', { name: 'Delete list' }))).not.toBe(plain)
  })
})
