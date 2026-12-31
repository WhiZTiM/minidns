import type { Page } from '@playwright/test'
import { expect, phone, test } from './fixtures'

// Without the movement of a drawer that opens.
test.use({
  start: '/blocklists/',
  viewport: { width: 1400, height: 800 },
  contextOptions: { reducedMotion: 'reduce' },
})

const getEdge = (page: Page) => page.getByRole('separator', { name: 'Width of the drawer' })

async function measureDrawer(page: Page) {
  await expect(getEdge(page)).toBeVisible()
  return page.getByRole('dialog').evaluate((drawer) => (drawer as HTMLElement).offsetWidth)
}

// Drags the edge to a place on the screen.
async function dragEdge(page: Page, x: number) {
  const { x: left, width } = (await getEdge(page).boundingBox())!
  await page.mouse.move(left + width / 2, 300)
  await page.mouse.down()
  await page.mouse.move(x + width / 2, 400, { steps: 5 })
  await page.mouse.up()
}

test('a drawer is made wider, and every drawer has that width, also after a reload', async ({ page }) => {
  await page.getByRole('link', { name: 'Trackers' }).click()
  expect(await measureDrawer(page)).toBe(480)
  await dragEdge(page, 800)
  expect(await measureDrawer(page)).toBe(600)
  await page.reload()
  expect(await measureDrawer(page)).toBe(600)
  // The form fills it: 24 px are left beside the last button.
  const save = (await page.getByRole('button', { name: 'Save' }).boundingBox())!
  expect(save.x + save.width).toBeCloseTo(1400 - 24, 0)
  await page.goto('/allowed-names')
  await page.getByRole('link', { name: 'cdn.example.net' }).click()
  expect(await measureDrawer(page)).toBe(600)
  // The editor of a local name needs more.
  await page.goto('/local-dns/home.example.com/names/nas.home.example.com')
  expect(await measureDrawer(page)).toBe(720)
})

test('a drawer keeps its usual width at least, and leaves a part of the page in sight', async ({ page }) => {
  await page.getByRole('link', { name: 'Trackers' }).click()
  await dragEdge(page, 1200)
  expect(await measureDrawer(page)).toBe(480)
  await dragEdge(page, 5)
  expect(await measureDrawer(page)).toBe(1160)
  await page.setViewportSize({ width: 1000, height: 800 })
  await expect.poll(() => measureDrawer(page)).toBe(760)
  await getEdge(page).dblclick()
  await expect.poll(() => measureDrawer(page)).toBe(480)
  await page.reload()
  expect(await measureDrawer(page)).toBe(480)
})

test('the arrow keys resize it, and the first control still gets the focus', async ({ page }) => {
  await page.getByRole('link', { name: 'Trackers' }).click()
  await expect(page.getByRole('button', { name: 'Close' })).toBeFocused()
  await getEdge(page).focus()
  await page.keyboard.press('ArrowLeft')
  expect(await measureDrawer(page)).toBe(512)
  await expect(getEdge(page)).toHaveAttribute('aria-valuenow', '512')
  await page.keyboard.press('Home')
  expect(await measureDrawer(page)).toBe(480)
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('a drawer fills the screen', async ({ page }) => {
    await page.evaluate(() => localStorage.setItem('drawer-width', '600'))
    await page.reload()
    await page.getByRole('link', { name: 'Trackers' }).click()
    const drawer = page.getByRole('dialog', { name: 'Trackers' })
    await expect(drawer).toBeVisible()
    await expect(getEdge(page)).toHaveCount(0)
    expect(await drawer.evaluate((element) => (element as HTMLElement).offsetWidth)).toBe(phone.width)
  })
})
