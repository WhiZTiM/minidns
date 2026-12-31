import { expect, phone, test } from './fixtures'

test.describe('with zones', () => {
  test.use({ start: '/local-dns' })

  test('a zone is added, and a public domain keeps its other names', async ({ page }) => {
    await page.getByRole('link', { name: 'Add zone' }).click()
    await page.getByRole('textbox', { name: 'Zone' }).fill('example.org')
    await expect(page.getByText('exists on the internet')).toBeVisible()
    await expect(page.getByRole('radio', { name: 'Is looked up as usual' })).toBeChecked()
    await page.keyboard.press('Enter')
    await expect(page.getByRole('heading', { name: 'example.org' })).toBeVisible()
    await expect(page.getByText('This zone has no names yet.')).toBeVisible()
  })

  test('a zone is changed and then deleted with its names', async ({ page }) => {
    await page.getByRole('link', { name: 'home.example.com' }).click()
    await page.getByRole('link', { name: 'Settings', exact: true }).last().click()
    await expect(page.getByText('Nothing has changed.')).toBeVisible()
    await page.getByRole('radio', { name: 'Is looked up as usual' }).check()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(page.getByText('Names that are not listed here are looked up as usual.')).toBeVisible()
    await page.getByRole('button', { name: 'Delete zone' }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog.getByRole('listitem')).toHaveCount(4)
    await dialog.getByRole('button', { name: 'Delete zone and 4 names' }).click()
    await expect(page.getByRole('heading', { name: 'Local DNS' })).toBeFocused()
    await expect(page.getByRole('link', { name: 'home.example.com' })).toHaveCount(0)
  })
})

test.describe('without a zone', () => {
  test.use({ start: '/local-dns?state=empty' })

  test('the first name brings its zone', async ({ page }) => {
    await page.getByRole('link', { name: 'Add name' }).click()
    await page.getByLabel('Name', { exact: true }).fill('nas.home.example.com')
    await expect(page.getByRole('textbox', { name: 'Zone' })).toHaveValue('home.example.com')
    await expect(page.getByRole('radio', { name: 'Does not exist' })).toBeChecked()
    await page.getByLabel('Points to').fill('192.0.2.10')
    await page.keyboard.press('Enter')
    await expect(page.getByRole('heading', { name: 'home.example.com' })).toBeVisible()
    await expect(page.getByRole('row', { name: /^nas/ })).toContainText('192.0.2.10')
  })
})

test.describe('on a phone', () => {
  test.use({ start: '/local-dns/home.example.com', viewport: phone })

  test('every answer of a name stands beside its clients', async ({ page }) => {
    await expect(page.getByRole('row', { name: /^nas/ })).toContainText('3 Guests: Name does not exist')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
})

test('a zone that does not exist offers nothing to do in it', async ({ page }) => {
  await page.goto('/local-dns/nothing.example.com')
  await expect(page.getByText('There is no zone nothing.example.com.')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Add name' })).toHaveCount(0)
})

test('a viewer reads zones and names, and changes nothing', async ({ page }) => {
  await page.goto('/local-dns/home.example.com?as=viewer')
  await expect(page.getByText('You can look at this but not change it.')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Add name' })).toHaveCount(0)
  await page.getByRole('link', { name: 'nas' }).click()
  await expect(page.getByRole('row', { name: /^Guests/ })).toContainText('Name does not exist')
  await expect(page.getByRole('textbox', { name: 'Points to' })).toHaveCount(0)
})
