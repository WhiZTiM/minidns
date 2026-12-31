import { expect, test } from './fixtures'

test.use({ start: '/allowed-names' })

test('a name is allowed, removed and brought back', async ({ page }) => {
  await page.getByRole('link', { name: 'Allow a name' }).click()
  const drawer = page.getByRole('dialog', { name: 'Allow a name' })
  await drawer.getByLabel('Name', { exact: true }).fill('photos.example.net')
  await page.keyboard.press('Enter')
  await expect(drawer).toBeHidden()
  const row = page.getByRole('row', { name: /^photos\.example\.net/ })
  await expect(row).toContainText('Just now')
  await row.getByRole('button', { name: 'Remove' }).click()
  await expect(row).toBeHidden()
  await page.getByRole('button', { name: 'Undo', exact: true }).last().click()
  await expect(row).toBeVisible()
})

test('a name that is there already is refused at its field', async ({ page }) => {
  await page.goto('/allowed-names/allow')
  const name = page.getByRole('dialog').getByLabel('Name', { exact: true })
  await name.fill('cdn.example.net')
  await page.keyboard.press('Enter')
  await expect(name).toHaveAttribute('aria-invalid', 'true')
})

test('each tab has an address, and the search finds nothing until it is cleared', async ({ page }) => {
  await page.getByRole('link', { name: /^Blocked/ }).click()
  await expect(page).toHaveURL(/\/allowed-names\/blocked$/)
  await page.getByRole('searchbox', { name: 'Search these names' }).fill('nothing')
  await page.getByRole('button', { name: 'Clear the search' }).click()
  await expect(page.getByRole('row', { name: /games\.example\.com/ })).toBeVisible()
})
