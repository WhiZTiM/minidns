import type { Page } from '@playwright/test'
import { expect, phone, test } from './fixtures'

const nas = '/local-dns/home.example.com/names/nas.home.example.com'

function getAnswers(page: Page) {
  return page.getByRole('list', { name: 'Answers' }).getByRole('listitem')
}

test.describe('a new name', () => {
  test.use({ start: '/local-dns/add-name' })

  test('one name with one address is two fields, and Back does not open them again', async ({ page }) => {
    await page.goto('/local-dns/home.example.com')
    await page.getByRole('link', { name: 'Add name' }).click()
    await expect(page.getByRole('dialog', { name: 'Add a name' })).toBeVisible()
    await page.getByLabel('Name', { exact: true }).fill('camera.home.example.com')
    await page.getByLabel('Points to').fill('192.0.2.60, 2001:db8::60')
    const summary = 'camera.home.example.com will be 192.0.2.60 and 2001:db8::60 for everyone.'
    await expect(page.getByText(summary)).toBeVisible()
    await page.keyboard.press('Enter')
    await expect(page.getByRole('row', { name: /^camera/ })).toContainText('192.0.2.60, 2001:db8::60')
    await page.goBack()
    await expect(page.getByLabel('Points to')).toHaveCount(0)
  })

  test('an address and a name together are refused, and nothing is lost', async ({ page }) => {
    const pointsTo = page.getByLabel('Points to')
    await page.getByLabel('Name', { exact: true }).fill('camera.home.example.com')
    await pointsTo.fill('192.0.2.60, nas.example.org')
    await page.getByRole('button', { name: 'Add name' }).click()
    await expect(page.getByText('An alias cannot be combined with addresses.')).toBeVisible()
    await expect(pointsTo).toBeFocused()
    await expect(pointsTo).toHaveValue('192.0.2.60, nas.example.org')
    await page.getByRole('button', { name: 'Cancel' }).click()
    await expect(page.getByRole('alertdialog')).toContainText('Discard your changes to camera.home.example.com?')
  })
})

test.describe('a name with one answer', () => {
  test.use({ start: '/local-dns/home.example.com/names/printer.home.example.com' })

  test('an exception is added above the answer that was there', async ({ page }) => {
    await page.getByRole('button', { name: 'Answer differently for some clients' }).click()
    await expect(page.getByRole('combobox', { name: 'Clients' })).toBeFocused()
    await page.keyboard.type('Guests')
    await page.keyboard.press('Enter')
    await page.getByRole('radio', { name: 'Name does not exist' }).check()
    await expect(page.getByText('will not exist for Guests, and will be 192.0.2.30 for everyone else.')).toBeVisible()
    await page.getByText('Try it').click()
    await page.getByLabel('As client').fill('192.0.2.140')
    await expect(page.getByText('Gets answer 1: the name does not exist.')).toBeVisible()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await page.getByRole('button', { name: 'More about printer' }).click()
    await expect(page.getByRole('table')).toContainText('Guests')
  })
})

test.describe('a name with several answers', () => {
  test.use({ start: nas })

  test('an answer is moved with its button and with keys, and its place is read out', async ({ page }) => {
    const up = page.getByRole('button', { name: 'Move Guests up' })
    await up.focus()
    await page.keyboard.press('Enter')
    await expect(page.getByRole('status').getByText('Guests, now answer 2 of 3')).toBeAttached()
    await expect(up).toBeFocused()
    await page.keyboard.press('Alt+ArrowUp')
    await expect(page.getByRole('status').getByText('Guests, now answer 1 of 3')).toBeAttached()
    await expect(up).toBeFocused()
    await expect(up).toHaveAttribute('aria-disabled', 'true')
    await expect(getAnswers(page)).toContainText(['Guests', 'VPN', 'TVs', 'Everyone else'])
  })

  test('a device is placed above the group that includes it', async ({ page }) => {
    await page.getByRole('button', { name: 'Add an answer for other clients' }).click()
    await page.keyboard.type('Living')
    await page.keyboard.press('Enter')
    const note = page.getByRole('paragraph').filter({ hasText: 'Placed above TVs, which includes 192.0.2.70 too.' })
    await expect(note).toBeVisible()
    await expect(getAnswers(page)).toContainText(['VPN', 'Living room TV', 'TVs', 'Guests', 'Everyone else'])
    await expect(page.locator(':focus')).toHaveRole('combobox')
  })

  test('an answer without clients is not saved', async ({ page }) => {
    await page.getByRole('button', { name: 'Add an answer for other clients' }).click()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(page.getByText('Add at least one client, or remove this answer.')).toBeVisible()
    await expect(page.locator(':focus')).toHaveRole('combobox')
  })

  test('a client that was typed but not chosen is not lost', async ({ page }) => {
    await page.getByRole('button', { name: /^Answer 2 TVs/ }).click()
    const clients = getAnswers(page).nth(1).getByRole('combobox', { name: 'Clients' })
    await clients.fill('192.0.2.9')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(page.getByText('Choose the client from the list, or remove what you typed.')).toBeVisible()
    await expect(clients).toBeFocused()
    await expect(clients).toHaveValue('192.0.2.9')
  })

  test('"Undo" brings a removed answer back and keeps what was done since', async ({ page }) => {
    await page.getByRole('button', { name: 'Remove TVs' }).click()
    await expect(getAnswers(page)).toHaveCount(3)
    await expect(page.locator(':focus')).toContainText('Guests')
    await expect(page.getByText('Removed the answer for TVs.').last()).toBeVisible()
    await page.getByRole('button', { name: 'Move Guests up' }).click()
    await page.getByRole('button', { name: 'Undo', exact: true }).click()
    await expect(getAnswers(page)).toContainText(['Guests', 'TVs', 'VPN', 'Everyone else'])
    await expect(page.locator(':focus')).toContainText('TVs')
    await expect(page.getByRole('dialog', { name: 'nas.home.example.com' })).toBeVisible()
  })

  test('the last answer that is left is for everyone', async ({ page }) => {
    for (const clients of ['VPN', 'TVs', 'Guests']) {
      await page.getByRole('button', { name: `Remove ${clients}` }).click()
    }
    await page.getByText('Try it').click()
    await expect(page.getByText('Everyone gets this answer.')).toBeVisible()
    await expect(page.getByText('Always last')).toBeHidden()
  })
})

test.describe('the drawer of a name', () => {
  test.use({ start: '/local-dns/home.example.com' })

  test('its row opens it at its address, and has the focus again after saving', async ({ page }) => {
    const link = page.getByRole('link', { name: 'printer' })
    const drawer = page.getByRole('dialog', { name: 'printer.home.example.com' })
    await link.focus()
    await page.keyboard.press('Enter')
    await expect(page).toHaveURL(/\/home\.example\.com\/names\/printer\.home\.example\.com$/)
    await drawer.getByLabel('Points to').fill('192.0.2.31')
    await page.keyboard.press('Enter')
    await expect(drawer).toBeHidden()
    await expect(page).toHaveURL(/\/home\.example\.com$/)
    await expect(page.getByRole('row', { name: /^printer/ })).toContainText('192.0.2.31')
    await expect(link).toBeFocused()
  })

  test('it is there after a reload, and Back closes it', async ({ page }) => {
    const drawer = page.getByRole('dialog', { name: 'nas.home.example.com' })
    await page.getByRole('row', { name: /^nas/ }).getByText('Everyone, 3 exceptions').click()
    await expect(getAnswers(page)).toHaveCount(4)
    await page.reload()
    await expect(getAnswers(page)).toHaveCount(4)
    await page.goBack()
    await expect(drawer).toBeHidden()
    await expect(page.getByRole('row', { name: /^nas/ })).toBeVisible()
  })

  test('changes are asked about, and kept if wanted', async ({ page }) => {
    await page.getByRole('link', { name: 'nas', exact: true }).click()
    await page.getByRole('button', { name: 'Move Guests up' }).click()
    await page.keyboard.press('Escape')
    const question = page.getByRole('alertdialog')
    await expect(question).toContainText('Discard your changes to nas.home.example.com?')
    await question.getByRole('button', { name: 'Keep editing' }).click()
    await expect(getAnswers(page)).toContainText(['VPN', 'Guests', 'TVs', 'Everyone else'])
    await page.goBack()
    await question.getByRole('button', { name: 'Discard changes' }).click()
    await expect(page.getByRole('dialog')).toHaveCount(0)
  })

  test('after a name is deleted the focus is on the next row', async ({ page }) => {
    await page.getByRole('link', { name: 'printer' }).focus()
    await page.keyboard.press('Enter')
    await page.getByRole('button', { name: 'Delete name' }).click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Delete name' }).click()
    await expect(page.getByRole('row', { name: /^printer/ })).toHaveCount(0)
    await expect(page.getByRole('link', { name: 'www' })).toBeFocused()
  })

  test('a name that is gone says so', async ({ page }) => {
    await page.goto('/local-dns/home.example.com/names/nothing.home.example.com')
    await expect(page.getByRole('dialog', { name: 'This name is gone' })).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByRole('row', { name: /^nas/ })).toBeVisible()
  })
})

test.describe('the zone itself', () => {
  test.use({ start: '/local-dns/home.example.com/names/home.example.com' })

  test('another record is added from the menu, and has to be complete', async ({ page }) => {
    await page.getByText('Advanced').click()
    await page.getByRole('button', { name: 'Add another record' }).click()
    await page.getByRole('menuitem', { name: /SRV/ }).click()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    const server = page.getByLabel('Server', { exact: true })
    await expect(server).toBeFocused()
    await expect(server).toHaveAttribute('aria-invalid', 'true')
  })
})

test.describe('an answer that is never used', () => {
  test.use({ start: `${nas}?state=warning` })

  test('one button puts it where it works', async ({ page }) => {
    await page.getByRole('button', { name: 'Move above 2' }).click()
    await expect(page.getByText('Never used.')).toBeHidden()
    await expect(getAnswers(page)).toContainText(['VPN', 'Living room TV', 'TVs', 'Guests', 'Everyone else'])
  })
})

test.describe('answers with different TXT records', () => {
  test.use({ start: `${nas}?state=records` })

  test('it is said before saving that they become the same', async ({ page }) => {
    await expect(page.getByText('saving gives all of them the ones under “Advanced”')).toBeVisible()
  })
})

test.describe('while no change can be saved', () => {
  test.use({ start: `${nas}?state=no-primary` })

  test('the question about deleting stays, with the reason', async ({ page }) => {
    await page.getByRole('button', { name: 'Delete name' }).click()
    const dialog = page.getByRole('alertdialog')
    await dialog.getByRole('button', { name: 'Delete name' }).click()
    await expect(dialog).toContainText('The cluster is choosing a primary.')
  })
})

test.describe('a name that someone else changed', () => {
  test.use({ start: `${nas}?state=conflict` })

  test('it is not deleted without a question', async ({ page }) => {
    await page.getByRole('button', { name: 'Delete name' }).click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Delete name' }).click()
    await expect(page.getByText('sam changed this name while you were editing.')).toBeVisible()
    await expect(page.getByRole('alertdialog')).toBeHidden()
  })

  test('both versions are shown, and mine can still be saved', async ({ page }) => {
    await page.getByRole('button', { name: 'Remove Guests' }).click()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(page.getByText('sam changed this name while you were editing.')).toBeVisible()
    await expect(page.getByRole('row', { name: /^Remembered for/ })).toContainText('1 hour')
    await expect(page.getByRole('dialog').locator(':focus')).toContainText('sam changed this name')
    await page.getByRole('button', { name: 'Keep editing mine' }).click()
    await expect(getAnswers(page)).toContainText(['VPN', 'TVs', 'Everyone else'])
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await page.getByRole('button', { name: 'More about nas' }).click()
    await expect(page.getByRole('table').getByText('192.0.2.11')).toBeVisible()
  })
})

test.describe('on a phone', () => {
  test.use({ start: nas, viewport: phone })

  test('one answer is open at a time, and is moved there', async ({ page }) => {
    await page.getByRole('button', { name: /^Answer 1 VPN/ }).click()
    await page.getByRole('button', { name: /^Answer 3 Guests/ }).click()
    await expect(getAnswers(page).getByRole('button', { expanded: true })).toHaveCount(1)
    await page.getByRole('button', { name: 'Move Guests up' }).click()
    await expect(getAnswers(page)).toContainText(['VPN', 'Guests', 'TVs', 'Everyone else'])
    await page.getByText('Try it').click()
    await expect(page.getByRole('table', { name: 'A client of each answer' })).toBeVisible()
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
})
