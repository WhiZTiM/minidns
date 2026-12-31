import { expect, phone, test } from './fixtures'

test.use({ start: '/blocklists' })

test('a list is turned off in its drawer, and on again with "Undo"', async ({ page }) => {
  const row = page.getByRole('row', { name: /^Ads/ })
  await row.getByText('182,040').click()
  const drawer = page.getByRole('dialog', { name: 'Ads' })
  await drawer.getByLabel('Use this list').uncheck()
  await expect(drawer.getByRole('status').getByText('Not saved yet')).toBeVisible()
  await drawer.getByRole('button', { name: 'Save' }).click()
  await expect(drawer).toBeHidden()
  await expect(row.getByText('Off', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Undo', exact: true }).click()
  await expect(row).toContainText('Updated 3 hours ago')
})

test('after a list is deleted from its drawer the focus is not lost', async ({ page }) => {
  await page.getByRole('link', { name: 'Malware' }).focus()
  await page.keyboard.press('Enter')
  await page.getByRole('button', { name: 'Delete list' }).focus()
  await page.keyboard.press('Enter')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete list' }).focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('row', { name: /^Malware/ })).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Social media' })).toBeFocused()
})

test('Ctrl and Enter in the form of a new group do not send the form around it', async ({ page }) => {
  await page.getByRole('link', { name: 'TV telemetry' }).click()
  const drawer = page.getByRole('dialog', { name: 'TV telemetry' })
  await drawer.getByRole('combobox', { name: 'Clients' }).fill('Printers')
  await page.keyboard.press('Enter')
  const group = drawer.getByRole('group', { name: 'New group' })
  await group.getByRole('combobox', { name: 'Addresses' }).fill('192.0.2.50')
  await page.keyboard.press('ControlOrMeta+Enter')
  await page.keyboard.press('ControlOrMeta+Enter')
  await expect(group).toBeHidden()
  await expect(drawer.getByRole('button', { name: 'Remove Printers' })).toBeVisible()
})

test('text that is typed but not chosen is not lost silently', async ({ page }) => {
  await page.getByRole('link', { name: 'TV telemetry' }).click()
  const drawer = page.getByRole('dialog', { name: 'TV telemetry' })
  const clients = drawer.getByRole('combobox', { name: 'Clients' })
  await clients.fill('Off')
  await drawer.getByRole('button', { name: 'Save' }).click()
  await expect(clients).toBeFocused()
  await expect(drawer.getByText('Choose the client from the list, or remove what you typed.')).toBeVisible()
})

test('a new list is fetched, and then blocks', async ({ page }) => {
  test.setTimeout(20_000)
  await page.getByRole('link', { name: 'Add list' }).click()
  await expect(page).toHaveURL(/\/blocklists\/add$/)
  const adding = page.getByRole('dialog', { name: 'Add a blocklist' })
  await adding.getByLabel('Address of the list').fill('https://lists.example.net/games.txt')
  await adding.getByLabel('Name', { exact: true }).fill('Games')
  await adding.getByRole('button', { name: 'Add list' }).click()
  await expect(adding).toBeHidden()
  const row = page.getByRole('row', { name: /^Games/ })
  await expect(row).toContainText('Being fetched')
  await row.getByRole('link', { name: 'Games' }).click()
  await expect(page.getByRole('dialog', { name: 'Games' })).toContainText('Download the list')
  await page.keyboard.press('Escape')
  await expect(row).toContainText('Updated', { timeout: 8_000 })
})

test('a list without an address is refused, and unsaved work is not left without a question', async ({ page }) => {
  await page.goto('/blocklists/add')
  await page.getByLabel('Name', { exact: true }).fill('Games')
  await page.getByRole('button', { name: 'Add list' }).click()
  await expect(page.getByLabel('Address of the list')).toBeFocused()
  await page.keyboard.press('Escape')
  const question = page.getByRole('alertdialog', { name: 'Discard your changes?' })
  await question.getByRole('button', { name: 'Keep editing' }).click()
  await expect(page.getByLabel('Name', { exact: true })).toHaveValue('Games')
})

test('Back closes the drawer of a list and asks about changes, and a reload keeps it', async ({ page }) => {
  await page.getByRole('link', { name: 'Ads' }).click()
  const drawer = page.getByRole('dialog', { name: 'Ads' })
  await page.reload()
  await drawer.getByLabel('Name', { exact: true }).fill('Adverts')
  await page.goBack()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Discard changes' }).click()
  await expect(drawer).toBeHidden()
  await expect(page).toHaveURL(/\/blocklists$/)
  await expect(page.getByRole('link', { name: 'Ads' })).toBeFocused()
})

test('an address that cannot be found is changed in the drawer, and the list is fetched again', async ({ page }) => {
  await page.goto('/blocklists/trackers/address')
  const drawer = page.getByRole('dialog', { name: 'Trackers' })
  const address = drawer.getByLabel('Address of the list')
  await expect(drawer.getByText('This address cannot be found.')).toBeVisible()
  await address.fill('https://lists.example.net/trackers')
  await expect(drawer.getByText('This address cannot be found.')).toBeHidden()
  await drawer.getByRole('button', { name: 'Save' }).click()
  await expect(drawer).toBeHidden()
  const row = page.getByRole('row', { name: /^Trackers/ })
  await expect(row).toContainText('Being updated')
  await row.getByRole('button', { name: 'More about Trackers' }).click()
  await expect(page.getByText('Its address leads to a web page.')).toBeVisible()
  await page.getByRole('link', { name: 'Change the address' }).click()
  await expect(drawer.getByText('This address leads to a web page, not to a list of names.')).toBeVisible()
  await address.fill('https://lists.example.net/trackers.txt')
  await drawer.getByRole('button', { name: 'Save' }).click()
  await expect(row).toContainText('Being updated')
})

test('a viewer sees the values of a list as text', async ({ page }) => {
  await page.goto('/blocklists/tv?as=viewer')
  const drawer = page.getByRole('dialog', { name: 'TV telemetry' })
  await expect(drawer.getByText('https://lists.example.org/tv.txt')).toBeVisible()
  await expect(drawer.getByRole('textbox')).toHaveCount(0)
  await expect(drawer.getByRole('button', { name: 'Save' })).toBeHidden()
  await page.goto('/blocklists/add?as=viewer')
  await expect(page.getByRole('row', { name: /^Ads/ })).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('the last row of a form does not cover the field that has the focus', async ({ page, browserName }) => {
    // Safari goes to fields only, unless Alt is held.
    const next = browserName === 'webkit' ? 'Alt+Tab' : 'Tab'
    await page.setViewportSize({ width: phone.width, height: 500 })
    await page.getByRole('link', { name: 'TV telemetry' }).click()
    const drawer = page.getByRole('dialog', { name: 'TV telemetry' })
    const save = drawer.getByRole('button', { name: 'Save' })
    await drawer.getByLabel('Name', { exact: true }).focus()
    for (const label of ['Only some clients', 'Remove TVs', 'Clients', 'Update this list every day', 'Use this list']) {
      await page.keyboard.press(next)
      const field = drawer.getByLabel(label, { exact: true })
      await expect(field).toBeFocused()
      const { y, height } = (await field.boundingBox())!
      expect(y + height).toBeLessThan((await save.boundingBox())!.y)
    }
  })

  test('nothing scrolls sideways, and the other actions are in a menu', async ({ page }) => {
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
    await page.getByRole('button', { name: 'More actions' }).click()
    await expect(page.getByRole('menuitem', { name: 'Update all now' })).toBeVisible()
  })
})
