import { expect, phone, test } from './fixtures'

test.use({ start: '/query-log' })

test('the log is filtered by a result, and the address keeps the filter', async ({ page }) => {
  await page.getByRole('combobox', { name: /filter/i }).fill('block')
  await page.getByRole('option', { name: 'Blocked', exact: true }).click()
  const rows = page.getByRole('table').getByRole('row')
  await expect(rows.filter({ hasText: 'Blocked by' })).not.toHaveCount(0)
  await expect(rows.filter({ hasText: 'Answered' })).toHaveCount(0)
  await expect(page).toHaveURL(/result=blocked/)
  await page.reload()
  await expect(page.getByRole('button', { name: 'Remove Blocked' })).toBeVisible()
  await expect(rows.filter({ hasText: 'Answered' })).toHaveCount(0)
})

test('a filter that nothing fits says so and is cleared', async ({ page }) => {
  await page.goto('/query-log?result=blocked&client=192.0.2.21&since=1h')
  await expect(page.getByText('No blocked queries from 192.0.2.21 in the last hour.')).toBeVisible()
  await page.getByRole('button', { name: 'Clear filters' }).click()
  await expect(page.getByRole('row', { name: /ads\.example\.com/ })).not.toHaveCount(0)
})

test('a blocked name is allowed from "Why?"', async ({ page }) => {
  await page.goto('/query-log/1')
  const drawer = page.getByRole('dialog', { name: 'ads.example.com' })
  await drawer.getByRole('button', { name: 'Allow name' }).click()
  await expect(page.locator(':focus')).toContainText('Allowed now.')
  await drawer.getByRole('button', { name: 'Undo' }).click()
  await expect(page.locator(':focus')).toContainText('Blocked for Living room TV.')
  await expect(drawer.getByRole('button', { name: 'Allow name' })).toBeVisible()
})

test('"Why?" on an older query keeps the older queries', async ({ page }) => {
  await page.getByRole('button', { name: 'Older' }).click()
  const links = page.getByRole('link', { name: 'Why?' })
  await expect(links).toHaveCount(40)
  await links.nth(33).focus()
  await page.keyboard.press('Enter')
  await page.getByRole('dialog').getByRole('button', { name: 'Close' }).click()
  await expect(links).toHaveCount(40)
  await expect(links.nth(33)).toBeFocused()
})

test('a filter that does not exist is left out', async ({ page }) => {
  await page.goto('/query-log?since=2h&result=nonsense&node=nothing')
  await expect(page.getByRole('row', { name: /ads\.example\.com/ })).not.toHaveCount(0)
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('a query opens with a tap on its row', async ({ page }) => {
    await page.getByRole('row', { name: /slow\.example\.org/ }).click()
    await expect(page.getByRole('dialog', { name: 'slow.example.org' })).toContainText('No answer')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
})
