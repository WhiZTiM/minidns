import { expect, phone, test } from './fixtures'

test.use({ start: '/' })

test('a menu that was closed leaves the page usable', async ({ page }) => {
  await page.getByRole('button', { name: /^ada/ }).click()
  await page.keyboard.press('Escape')
  await page.getByRole('navigation').getByRole('link', { name: 'Blocklists' }).click()
  await expect(page.getByRole('heading', { name: 'Blocklists' })).toBeFocused()
  await expect(page.getByRole('navigation').getByRole('link', { name: 'Blocklists' })).toHaveAttribute('aria-current')
  await page.goBack()
  await expect(page).toHaveTitle(/Dashboard/)
})

test('the status names the worst problem, counts the others and leads to each', async ({ page }) => {
  await page.getByRole('button', { name: 'Degraded: nas-1 unreachable and 1 more' }).click()
  const status = page.getByRole('dialog', { name: 'Status' })
  await expect(status.getByText('No answer for 4 minutes')).toBeVisible()
  await expect(status.getByRole('button')).toHaveCount(0)
  await status.getByRole('link', { name: 'Open list' }).click()
  const list = page.getByRole('dialog', { name: 'Trackers' })
  await expect(list).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(list).toBeHidden()

  await page.getByRole('button', { name: /^Degraded/ }).click()
  await status.getByRole('link', { name: 'Open cluster' }).click()
  await expect(page).toHaveURL(/\/cluster$/)
})

test('all is well without a count', async ({ page }) => {
  await page.goto('/?state=fine')
  await expect(page.getByRole('button', { name: 'Healthy', exact: true })).toBeVisible()
})

test('a pause is ended from the status of any page', async ({ page }) => {
  await page.goto('/?state=fine')
  // The button moves when the numbers arrive.
  await page.getByText('queries from').waitFor()
  await page.getByRole('button', { name: 'Pause ad blocking?' }).click()
  await page.getByRole('button', { name: '5 min' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await page.getByRole('navigation').getByRole('link', { name: 'Query log' }).click()
  await page.getByRole('button', { name: /^Blocking paused until \d\d:\d\d$/ }).click()
  await page.getByRole('dialog', { name: 'Status' }).getByRole('button', { name: 'Resume ad blocking' }).click()
  await expect(page.getByRole('button', { name: 'Healthy' })).toBeVisible()
})

test('a search opens the lookup', async ({ page }) => {
  await page.getByRole('combobox', { name: 'Search' }).fill('nas.home.example.com')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/lookup\?name=nas\.home\.example\.com/)
})

test('Back returns to the place where the page was left', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 500 })
  await page.goto('/query-log')
  await page.getByLabel('Show new queries as they arrive').uncheck()
  await page.getByRole('row', { name: /banner\.example\.org/ }).waitFor()
  await page.evaluate(() => scrollTo(0, 300))
  await page.getByRole('navigation').getByRole('link', { name: 'Blocklists' }).click()
  await expect(page.getByRole('heading', { name: 'Blocklists' })).toBeVisible()
  await page.goBack()
  await expect.poll(() => page.evaluate(() => scrollY)).toBe(300)
  await page.reload()
  await expect.poll(() => page.evaluate(() => scrollY)).toBe(300)
})

test('Back does not open a drawer again that was closed', async ({ page }) => {
  await page.goto('/lookup')
  await page.goto('/query-log?result=blocked')
  const drawer = page.getByRole('dialog')
  await page.getByRole('link', { name: 'Why?' }).nth(1).click()
  await drawer.getByRole('button', { name: 'Close' }).click()
  await expect(drawer).toBeHidden()
  await expect(page).toHaveURL(/\/query-log\?result=blocked$/)
  await page.goBack()
  await expect(page).toHaveURL(/\/lookup$/)

  // Opened by its link, it has no page behind it.
  await page.goto('/blocklists/tv')
  await drawer.getByRole('button', { name: 'Close' }).click()
  await expect(page).toHaveURL(/\/blocklists$/)
  await page.goBack()
  await expect(page).toHaveURL(/\/lookup$/)
})

test('a drawer with changes is closed after the question, and saving leaves no form behind Back', async ({ page }) => {
  await page.goto('/blocklists')
  await page.getByRole('link', { name: 'TV telemetry' }).click()
  await page.getByRole('dialog').getByLabel('Use this list').uncheck()
  await page.keyboard.press('Escape')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Discard changes' }).click()
  await expect(page).toHaveURL(/\/blocklists$/)

  await page.getByRole('link', { name: 'Add list' }).click()
  await page.getByLabel('Address of the list').fill('https://lists.example.net/games.txt')
  await page.getByLabel('Name', { exact: true }).fill('Games')
  await page.getByRole('button', { name: 'Add list' }).click()
  await expect(page).toHaveURL(/\/blocklists$/)
  await page.goBack()
  await expect(page).toHaveTitle(/Dashboard/)
})

test('an address that leads nowhere says so', async ({ page }) => {
  await page.goto('/nothing')
  await expect(page.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('the menu leads to a page and closes', async ({ page }) => {
    await page.getByRole('button', { name: 'Menu' }).click()
    await page.getByRole('dialog').getByRole('link', { name: 'Allowed and blocked' }).click()
    await expect(page.getByRole('dialog')).toBeHidden()
    await expect(page.getByRole('heading', { name: 'Allowed and blocked' })).toBeFocused()
  })
})
