import { expect, test } from './fixtures'

test.use({ start: '/allowed-names' })

test('a name is allowed, removed and brought back', async ({ page }) => {
  await page.getByRole('link', { name: 'Allow a name' }).click()
  const drawer = page.getByRole('dialog', { name: 'Add an allowed name' })
  await drawer.getByLabel('Name', { exact: true }).fill('photos.example.net')
  await page.keyboard.press('Enter')
  await expect(drawer).toBeHidden()
  const row = page.getByRole('row', { name: /^photos\.example\.net/ })
  await expect(row).toContainText('Just now')
  await row.getByText('Just now').click()
  await page.getByRole('dialog').getByRole('button', { name: 'Remove name' }).click()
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

test('a name is changed in its drawer, and the focus is on its row after that', async ({ page }) => {
  const row = page.getByRole('row', { name: /^shop\.example\.com/ })
  await row.getByText('Only this name').click()
  await expect(page).toHaveURL(/\/allowed-names\/names\//)
  await page.reload()
  const drawer = page.getByRole('dialog', { name: 'shop.example.com' })
  await drawer.getByRole('radio', { name: /every name below it/ }).check()
  await drawer.getByRole('button', { name: 'Save' }).click()
  await expect(drawer).toBeHidden()
  await expect(row).toContainText('And every name below it')
  await expect(row.getByRole('link', { name: 'shop.example.com' })).toBeFocused()
})

test('a viewer reads a name in the same drawer, over the tab that it is on', async ({ page }) => {
  await page.goto('/allowed-names/names/block%20games.example.com?as=viewer')
  const drawer = page.getByRole('dialog', { name: 'games.example.com' })
  await expect(drawer).toContainText('games.example.com and every name below it')
  await expect(drawer.getByRole('radio')).toHaveCount(0)
  await drawer.getByRole('button', { name: 'Close' }).click()
  await expect(page).toHaveURL(/\/allowed-names\/blocked/)
})

test('each tab has an address, and the search finds nothing until it is cleared', async ({ page }) => {
  await page.getByRole('link', { name: /^Blocked/ }).click()
  await expect(page).toHaveURL(/\/allowed-names\/blocked$/)
  await page.getByRole('searchbox', { name: 'Search these names' }).fill('nothing')
  await page.getByRole('button', { name: 'Clear the search' }).click()
  await expect(page.getByRole('row', { name: /games\.example\.com/ })).toBeVisible()
})
