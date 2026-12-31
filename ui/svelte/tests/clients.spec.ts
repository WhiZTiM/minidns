import type { Page } from '@playwright/test'
import { expect, test } from './fixtures'

const getField = (page: Page) => page.getByRole('combobox', { name: 'Clients', exact: true })
// The field of its own specimen: the label, the chips and the input.
const getFrame = (page: Page) => page.locator('.frame', { has: getField(page) })
const getChips = (page: Page) => getFrame(page).getByRole('button', { name: /^Remove / })
const getChip = (page: Page, text: string) =>
  getFrame(page).getByRole('button', { name: `Remove ${text}`, exact: true })

test('a group and a typed range are chosen and removed with keys alone', async ({ page }) => {
  const field = getField(page)
  await field.focus()
  await expect(page.getByRole('listbox')).toBeHidden()

  await page.keyboard.type('tv')
  await expect(page.getByRole('option')).toHaveText([/^TVs/, /^Living room TV/, /New group “tv”/])
  await page.keyboard.press('Enter')
  await expect(field).toHaveValue('')
  await expect(field).toBeFocused()
  await expect(page.getByRole('option')).toHaveCount(0)
  await expect(getChip(page, 'TVs')).toBeVisible()

  await page.keyboard.type('2001:DB8:0::/48')
  await expect(page.getByRole('option')).toHaveText('Use 2001:db8::/48')
  await page.keyboard.press('Enter')
  await expect(getChip(page, '2001:db8::/48')).toBeVisible()

  await page.keyboard.press('Backspace')
  await expect(getChips(page)).toHaveCount(2)
  await expect(field).toBeFocused()
})

test('a range that is a group offers the group first', async ({ page }) => {
  await getField(page).fill('192.0.2.140/26')
  await expect(page.getByRole('option')).toHaveText(['Use the group Guests', 'Use 192.0.2.128/26'])
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('Enter')
  await expect(getChip(page, '192.0.2.128/26')).toBeVisible()
})

test('text that was not chosen is not lost in silence', async ({ page }) => {
  const field = getField(page)
  await field.fill('nobody')
  await page.keyboard.press('Tab')
  await expect(field).toHaveAccessibleDescription(/“nobody” is not a known client or an address/)
  await field.fill('192.0.2.9')
  await page.keyboard.press('Tab')
  await expect(field).toHaveAccessibleDescription(/192.0.2.9 is not added yet/)
})

test('a new group is made with keys alone', async ({ page }) => {
  await getField(page).fill('Printers')
  await page.keyboard.press('Enter')
  const form = page.getByRole('group', { name: 'New group' })
  await expect(form.getByLabel('Name')).toBeFocused()
  await expect(form.getByLabel('Name')).toHaveValue('Printers')

  await page.keyboard.press('Enter')
  await expect(form.getByRole('combobox')).toHaveAccessibleDescription(/Add at least one address/)
  await page.keyboard.press('Tab')
  await page.keyboard.type('192.0.2.50')
  await page.keyboard.press('Enter')
  await expect(form.getByRole('button', { name: 'Remove 192.0.2.50' })).toBeVisible()
  await page.keyboard.press('Enter')

  await expect(form).toBeHidden()
  await expect(getChip(page, 'Printers')).toBeVisible()
  await expect(getField(page)).toBeFocused()

  await page.keyboard.type('Printers')
  await page.keyboard.press('Enter')
  await page.keyboard.press('Enter')
  await expect(form.getByLabel('Name')).toHaveAccessibleDescription('There is a group Printers already.')
})

test('a known device is offered once, and an open form for a group is not offered again', async ({ page }) => {
  await getField(page).fill('192.0.2.70')
  await expect(page.getByRole('option')).toHaveText(/^Living room TV/)
  await getField(page).fill('Printers')
  await page.keyboard.press('Enter')
  await getField(page).fill('Cameras')
  await expect(page.getByRole('option')).toHaveCount(0)
})

test('the error for text that was left does not move what is being clicked', async ({ page }) => {
  await getField(page).fill('nobody')
  const other = page.getByRole('combobox', { name: 'Many clients' })
  await other.scrollIntoViewIfNeeded()
  const { x, y, width } = (await other.boundingBox())!
  await page.mouse.move(x + width / 2, y + 4)
  await page.mouse.down()
  expect((await other.boundingBox())!.y).toBe(y)
  await page.mouse.up()
  await expect(other).toBeFocused()
  await expect(getField(page)).toHaveAccessibleDescription(/“nobody” is not a known client/)
})

test.describe('with a finger', () => {
  test.use({ hasTouch: true })

  test('the error for text that was left does not move what is being tapped', async ({ page }) => {
    await getField(page).fill('nobody')
    const many = page.locator('.frame', { has: page.getByRole('combobox', { name: 'Many clients' }) })
    const chip = many.getByRole('button', { name: 'Remove Kids' })
    await chip.scrollIntoViewIfNeeded()
    const { x, y, width } = (await chip.boundingBox())!
    await page.touchscreen.tap(x + width / 2, y + 4)
    await expect(chip).toBeHidden()
    await expect(getField(page)).toHaveAccessibleDescription(/“nobody” is not a known client/)
  })
})
