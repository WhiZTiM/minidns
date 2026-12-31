import { expect, phone, test } from './fixtures'

test.describe('with zones', () => {
  test.use({ start: '/local-dns' })

  test('a zone is added over the zones, and a public domain keeps its other names', async ({ page }) => {
    await page.getByRole('link', { name: 'Add zone' }).click()
    await expect(page).toHaveURL(/\/local-dns\/add-zone$/)
    const drawer = page.getByRole('dialog', { name: 'Add a zone' })
    await drawer.getByRole('textbox', { name: 'Zone' }).fill('example.org')
    await expect(drawer.getByText('exists on the internet')).toBeVisible()
    await expect(drawer.getByRole('radio', { name: 'Is looked up as usual' })).toBeChecked()
    await page.keyboard.press('Enter')
    await expect(drawer).toBeHidden()
    await expect(page).toHaveURL(/\/local-dns$/)
    await expect(page.getByRole('row', { name: /^example\.org/ })).toContainText('0')
  })

  test('a zone that was typed is not lost without a question', async ({ page }) => {
    await page.getByRole('link', { name: 'Add zone' }).click()
    const drawer = page.getByRole('dialog', { name: 'Add a zone' })
    await drawer.getByRole('textbox', { name: 'Zone' }).fill('example.org')
    await page.goBack()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Keep editing' }).click()
    await expect(drawer.getByRole('textbox', { name: 'Zone' })).toHaveValue('example.org')
    await page.keyboard.press('Escape')
    await page.getByRole('alertdialog').getByRole('button', { name: 'Discard changes' }).click()
    await expect(drawer).toBeHidden()
  })

  test('a zone is changed and then deleted with its names', async ({ page }) => {
    await page.getByRole('link', { name: 'home.example.com' }).click()
    await page.getByRole('link', { name: 'Zone settings' }).click()
    const drawer = page.getByRole('dialog', { name: 'home.example.com' })
    await drawer.getByRole('radio', { name: 'Is looked up as usual' }).check()
    await drawer.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(drawer).toBeHidden()
    await expect(page.getByText('Names that are not listed here are looked up as usual.')).toBeVisible()
    await page.getByRole('link', { name: 'Zone settings' }).click()
    await drawer.getByRole('button', { name: 'Delete zone' }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog.getByRole('listitem')).toHaveCount(4)
    await dialog.getByRole('button', { name: 'Delete zone and 4 names' }).click()
    await expect(page.getByRole('heading', { name: 'Local DNS' })).toBeFocused()
    await expect(page.getByRole('link', { name: 'home.example.com' })).toHaveCount(0)
  })
})

test('the settings of a zone have an address, and Back closes them', async ({ page }) => {
  await page.goto('/local-dns/home.example.com')
  await page.getByRole('link', { name: 'Zone settings' }).click()
  await expect(page).toHaveURL(/\/home\.example\.com\/settings$/)
  const drawer = page.getByRole('dialog', { name: 'home.example.com' })
  await page.reload()
  await expect(drawer).toBeVisible()
  await page.goBack()
  await expect(drawer).toBeHidden()
  await expect(page.getByRole('row', { name: /^nas/ })).toBeVisible()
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
    await expect(page.getByRole('row', { name: /^home\.example\.com/ })).toContainText('1')
    await page.getByRole('link', { name: 'home.example.com' }).click()
    await expect(page.getByRole('row', { name: /^nas/ })).toContainText('192.0.2.10')
  })
})

test.describe('on a phone', () => {
  test.use({ start: '/local-dns/home.example.com', viewport: phone })

  test('every answer of a name stands beside its clients', async ({ page }) => {
    await page.getByRole('button', { name: 'More about nas' }).click()
    await expect(page.getByRole('table')).toContainText('3 Guests: Name does not exist')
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
  const name = page.getByRole('dialog', { name: 'nas.home.example.com' })
  await expect(name.getByRole('row', { name: /^Guests/ })).toContainText('Name does not exist')
  await expect(name.getByRole('textbox')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await page.getByRole('link', { name: 'Zone settings' }).click()
  const settings = page.getByRole('dialog', { name: 'home.example.com', exact: true })
  await expect(settings).toContainText('Does not exist')
  await expect(settings.getByRole('radio')).toHaveCount(0)
  await expect(settings.getByRole('button', { name: 'Delete zone' })).toHaveCount(0)
})
