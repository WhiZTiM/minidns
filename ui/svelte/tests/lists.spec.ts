import { expect, test } from './fixtures'

test('Select is used with keys alone and has a value in its form', async ({ page }) => {
  const select = page.getByRole('combobox', { name: 'Upstream group' })
  await select.focus()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByRole('option', { name: 'Default' })).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('End')
  await expect(page.locator('[data-highlighted]')).toHaveText(/VPN resolver/)
  await page.keyboard.type('fam')
  await expect(page.locator('[data-highlighted]')).toHaveText(/Family filter/)
  await page.keyboard.press('Enter')

  await expect(select).toHaveText('Family filter')
  await expect(select).toBeFocused()
  const value = await page.locator('#select-form').evaluate((form: HTMLFormElement) => new FormData(form).get('group'))
  expect(value).toBe('family')
})

test('Menu is used with keys alone, and says why an item is disabled', async ({ page }) => {
  const button = page.getByRole('button', { name: 'Pause blocking' })
  await button.focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('menuitem', { name: 'Prefer this node as primary' })).toBeFocused()
  await page.keyboard.type('res')
  const restart = page.getByRole('menuitem', { name: /Restart it does not answer/ })
  await expect(restart).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(page.getByText('Chosen: nothing')).toBeVisible()
  await expect(restart).toBeVisible()

  await page.keyboard.press('Home')
  await page.keyboard.press('Enter')
  await expect(page.getByText('Chosen: prefer')).toBeVisible()
  await expect(button).toBeFocused()
})

test('a dialog from a menu gives the focus back to the button of the menu', async ({ page }) => {
  const button = page.getByRole('button', { name: 'Pause blocking' })
  await button.focus()
  await page.keyboard.press('Enter')
  await page.getByRole('menuitem', { name: 'Remove from the cluster' }).click()
  await expect(page.getByRole('alertdialog').getByRole('button', { name: 'Cancel' })).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(button).toBeFocused()
})

test('an open list lies over what follows it', async ({ page }) => {
  await page.getByRole('combobox', { name: 'Upstream group' }).click()
  const option = page.getByRole('option', { name: /Family filter/ })
  await expect(option).toBeVisible()
  // The list is drawn a moment before it is moved to its place.
  const isOnTop = () =>
    option.evaluate((element) => {
      const { x, y, width, height } = element.getBoundingClientRect()
      return element.contains(document.elementFromPoint(x + width / 2, y + height / 2))
    })
  await expect.poll(isOnTop).toBe(true)
})
