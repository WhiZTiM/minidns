import { expect, phone, test } from './fixtures'

test.use({ start: '/lookup' })

test('a name is looked up as another client', async ({ page }) => {
  const name = page.getByLabel('Name', { exact: true })
  await page.getByRole('button', { name: 'Look up' }).click()
  await expect(name).toHaveAccessibleDescription(/Type a name/)
  await name.fill('nas.home.example.com')
  await page.getByRole('combobox', { name: 'As client' }).fill('guests')
  await page.getByRole('option', { name: /Guests/ }).click()
  await name.press('Enter')
  await expect(page.getByRole('heading', { name: 'Guests are told that this name does not exist.' })).toBeVisible()
  await expect(name).toBeFocused()
  await page.getByRole('link', { name: 'Edit this name' }).click()
  await expect(page).toHaveURL(/\/local-dns\/home\.example\.com\/names\/nas\.home\.example\.com$/)
  await page.goBack()
  await expect(name).toHaveValue('nas.home.example.com')
})

test('typing can start at once, also when coming from another page', async ({ page }) => {
  const name = page.getByLabel('Name', { exact: true })
  await expect(name).toBeFocused()
  await page.getByRole('link', { name: 'Upstreams' }).click()
  await expect(page.getByRole('heading', { name: 'Upstreams', exact: true })).toBeVisible()
  await page.getByRole('link', { name: 'Lookup', exact: true }).click()
  await expect(name).toBeFocused()
  await page.keyboard.type('nas.home.example.com')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/name=nas\.home\.example\.com/)
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('the keyboard does not open by itself', async ({ page }) => {
    await expect(page.getByRole('button', { name: 'Look up' })).toBeVisible()
    await expect(page.getByLabel('Name', { exact: true })).not.toBeFocused()
  })
})

test('a blocked name is allowed, and the answer changes until "Undo"', async ({ page }) => {
  await page.goto('/lookup?name=ads.example.com&client=192.0.2.70')
  const blocked = page.getByRole('heading', { name: 'Blocked for Living room TV.' })
  await expect(blocked).toBeVisible()
  await page.getByRole('button', { name: 'Allow name' }).click()
  await expect(blocked).toBeHidden()
  await page.getByRole('button', { name: 'Undo', exact: true }).click()
  await expect(blocked).toBeVisible()
})

test('nothing is sent upstream before it is asked for', async ({ page }) => {
  await page.goto('/lookup?name=www.example.org')
  await expect(page.getByText('Nothing has been sent yet.')).toBeVisible()
  await page.getByRole('button', { name: 'Ask upstream now' }).click()
  await expect(page.getByText('Nothing has been sent yet.')).toBeHidden()
  await expect(page.getByRole('button', { name: 'Ask upstream now' })).toBeHidden()
  await expect(page.getByRole('heading', { name: 'Lookup' })).toBeFocused()
})
