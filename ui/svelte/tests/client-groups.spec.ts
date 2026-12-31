import { expect, phone, test } from './fixtures'

test.use({ start: '/client-groups' })

test('a group that is in use is not deleted, and says what uses it', async ({ page }) => {
  await page.getByRole('link', { name: 'TVs' }).click()
  await page.getByRole('dialog', { name: 'TVs' }).getByRole('button', { name: 'Delete group' }).click()
  const refusal = page.getByRole('alertdialog', { name: 'The group TVs is in use' })
  await refusal.getByRole('link', { name: 'TV telemetry' }).click()
  await expect(page).toHaveURL(/\/blocklists\/tv$/)
  await expect(page.getByRole('dialog', { name: 'TV telemetry' })).toBeVisible()
})

test('a group is added, and deleted while nothing uses it', async ({ page }) => {
  await page.getByRole('link', { name: 'Add group' }).click()
  const drawer = page.getByRole('dialog', { name: 'Add a client group' })
  await drawer.getByLabel('Name', { exact: true }).fill('Printers')
  await drawer.getByRole('button', { name: 'Add group' }).click()
  await expect(drawer.getByRole('combobox')).toBeFocused()
  await drawer.getByRole('combobox').fill('192.0.2.50')
  await page.keyboard.press('Enter')
  await drawer.getByRole('button', { name: 'Add group' }).click()
  const row = page.getByRole('row', { name: /^Printers/ })
  await expect(row).toContainText('192.0.2.50')
  await row.getByRole('link', { name: 'Printers' }).click()
  await page.getByRole('button', { name: 'Delete group' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete group' }).click()
  await expect(row).toHaveCount(0)
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('a device without a group is added to one', async ({ page }) => {
    const devices = page.getByRole('listitem').filter({ hasText: 'Add to a group' })
    await expect(devices.first()).toBeVisible()
    const count = await devices.count()
    await devices.first().getByRole('button').click()
    await page.getByRole('menuitem', { name: 'TVs' }).click()
    await expect(page.getByText(/^Added .* to TVs\.$/)).toBeVisible()
    await expect(devices).toHaveCount(count - 1)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
})
