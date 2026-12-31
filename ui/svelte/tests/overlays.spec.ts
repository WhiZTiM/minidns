import { expect, phone, test } from './fixtures'

test('Escape closes one layer at a time, and the focus returns', async ({ page }) => {
  const opener = page.getByRole('button', { name: 'Open the list' })
  await opener.focus()
  await page.keyboard.press('Enter')
  const drawer = page.getByRole('dialog', { name: 'TV telemetry' })
  await drawer.getByRole('combobox', { name: 'Upstream group' }).focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('listbox')).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(page.getByRole('listbox')).toBeHidden()
  await expect(drawer).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(drawer).toBeHidden()
  await expect(opener).toBeFocused()
})

test('a drawer with changes asks before it closes', async ({ page }) => {
  await page.getByRole('button', { name: 'Open the list' }).click()
  const drawer = page.getByRole('dialog', { name: 'TV telemetry' })
  await drawer.getByLabel('Name').fill('TV')
  await page.keyboard.press('Escape')

  const question = page.getByRole('alertdialog', { name: 'Discard your changes to TV telemetry?' })
  await expect(question.getByRole('button', { name: 'Keep editing' })).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(question).toBeHidden()
  await expect(drawer.getByLabel('Name')).toBeFocused()

  await page.mouse.click(5, 5)
  await question.getByRole('button', { name: 'Discard changes' }).click()
  await expect(drawer).toBeHidden()
})

test('a wide drawer keeps its last row in sight', async ({ page }) => {
  await page.getByRole('button', { name: 'Wide, without a form' }).click()
  const drawer = page.getByRole('dialog', { name: 'home automation' })
  await expect.poll(async () => (await drawer.boundingBox())!.width).toBe(720)
  await page.setViewportSize(phone)
  await expect.poll(async () => (await drawer.boundingBox())!.width).toBe(phone.width)
  const close = (await drawer.getByRole('button', { name: 'Close' }).last().boundingBox())!
  expect(close.y + close.height).toBeGreaterThan(phone.height - 20)
})

test('the focus goes to the title when what opened a drawer is deleted', async ({ page }) => {
  await page.getByRole('button', { name: 'Open the list' }).focus()
  await page.keyboard.press('Enter')
  await page.getByRole('button', { name: 'Delete list' }).focus()
  await page.keyboard.press('Enter')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete list' }).focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { name: 'Components' })).toBeFocused()
})

test('a dialog waits for the name, and a click beside it does nothing', async ({ page }) => {
  await page.getByRole('button', { name: 'Type the name' }).click()
  const dialog = page.getByRole('alertdialog', { name: 'Remove nas-1 from the cluster?' })
  const remove = dialog.getByRole('button', { name: 'Remove node' })
  await expect(dialog.getByRole('button', { name: 'Cancel' })).toBeFocused()
  await page.mouse.click(5, 5)
  await remove.click({ force: true })
  await expect(dialog).toBeVisible()
  await dialog.getByLabel('Type nas-1 to confirm').fill('nas-1')
  await remove.click()
  await expect(dialog).toBeHidden()
})

test('undoing may show a message of its own', async ({ page }) => {
  await page.getByRole('button', { name: 'With “Undo”' }).click()
  await page.getByRole('button', { name: 'Undo', exact: true }).click()
  await expect(page.getByText('The list Ads is on.')).toBeVisible()
})

test('after a decision in the "Why?" drawer the focus is on the new answer', async ({ page }) => {
  await page.getByRole('button', { name: 'Why?' }).click()
  const drawer = page.getByRole('dialog', { name: 'ads.example.com' })
  await expect(drawer.getByText('Local names')).toBeHidden()
  await drawer.getByText('How minidns decided').click()
  await drawer.getByRole('button', { name: 'Allow name' }).focus()
  await page.keyboard.press('Enter')
  await expect(page.locator(':focus')).toContainText('Allowed now.')

  // The browser tells the page a moment after the click that the steps were opened, and a test is faster than that.
  await expect.poll(() => page.evaluate(() => localStorage.getItem('query-steps'))).toBe('open')
  await page.reload()
  await page.getByRole('button', { name: 'Why?' }).click()
  await expect(drawer.getByText('Local names')).toBeVisible()
})
