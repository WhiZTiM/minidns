import { expect, phone, test } from './fixtures'

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('a table keeps its roles and nothing scrolls sideways', async ({ page }) => {
    const table = page.getByRole('table', { name: 'Allowed names' })
    await expect(table.getByRole('rowheader')).toHaveCount(3)
    await expect(table.getByRole('row').nth(1).getByRole('cell')).toHaveCount(4)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })

  test('a tap on the row opens the other columns, and not what stands in the row', async ({ page }) => {
    const table = page.getByRole('table', { name: 'Allowed names' })
    const more = table.getByRole('button', { name: 'More about cdn.example.net' })
    await expect(table.getByText('3 days ago by ada')).toBeHidden()
    await table.getByRole('row', { name: /cdn.example.net/ }).getByText('Only this name').click()
    await expect(more).toHaveAttribute('aria-expanded', 'true')
    await expect(table.getByRole('cell', { name: 'Added 3 days ago by ada' })).toBeVisible()

    await more.focus()
    await page.keyboard.press('Enter')
    await expect(more).toHaveAttribute('aria-expanded', 'false')
    await table.getByRole('row', { name: /cdn.example.net/ }).getByRole('button', { name: 'Remove' }).click()
    await expect(table.getByRole('rowheader')).toHaveCount(2)
    await expect(table.locator('[aria-expanded="true"]')).toHaveCount(0)
  })

  test('the menu of a row is in its opened part, and does not close the row', async ({ page }) => {
    const table = page.getByRole('table', { name: 'Nodes' })
    const more = table.getByRole('button', { name: 'More about pi-2' })
    await expect(table.getByRole('button', { name: 'Actions for pi-2' })).toBeHidden()
    await more.click()
    await table.getByRole('button', { name: 'Actions for pi-2' }).click()
    await page.getByRole('menuitem', { name: 'Remove from the cluster' }).click()
    await expect(more).toHaveAttribute('aria-expanded', 'true')
  })

  test('choosing in the list of a Select does not open its row', async ({ page }) => {
    const table = page.getByRole('table', { name: 'Memory' })
    await table.getByRole('combobox', { name: 'Memory on pi-1' }).click()
    // The edge of the list, beside the options.
    await page.getByRole('listbox').click({ position: { x: 2, y: 2 } })
    await page.getByRole('option', { name: '64MB' }).click()
    await expect(table.getByRole('combobox', { name: 'Memory on pi-1' })).toHaveText('64MB')
    await expect(table.getByRole('button', { name: 'More about pi-1' })).toHaveAttribute('aria-expanded', 'false')
  })
})

test('a table has a frame, except where it is stacked', async ({ page }) => {
  const table = page.getByRole('table', { name: 'Allowed names' })
  await expect(table.locator('..')).toHaveCSS('border-top-width', '1px')
  await page.setViewportSize(phone)
  await expect(table.locator('..')).toHaveCSS('border-top-width', '0px')
})

test('a click on a row opens its detail, but selecting text does not', async ({ page }) => {
  const client = page.getByRole('table', { name: 'Queries' }).getByText('Office laptop')
  await client.scrollIntoViewIfNeeded()
  const { x, y, width, height } = (await client.boundingBox())!
  await page.mouse.move(x + 2, y + height / 2)
  await page.mouse.down()
  await page.mouse.move(x + Math.min(width, 80), y + height / 2, { steps: 5 })
  await page.mouse.up()
  expect(await page.evaluate(() => String(getSelection()))).not.toBe('')
  await expect(page).not.toHaveURL(/#query/)

  await page.getByRole('table', { name: 'Queries' }).getByText('13:57:58').click()
  await expect(page).toHaveURL(/#query-3$/)
})

test('after a row is removed the focus goes to the next one, and to the title after the last', async ({ page }) => {
  const table = page.getByRole('table', { name: 'Allowed names' })
  const removeButtons = table.getByRole('button', { name: 'Remove' })
  await removeButtons.nth(1).focus()
  await page.keyboard.press('Enter')
  await expect(table.getByRole('row', { name: /pay.example.com/ }).getByRole('button')).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(table.getByRole('row', { name: /cdn.example.net/ }).getByRole('button')).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(page.getByText('No name is allowed by hand.')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Components' })).toBeFocused()
})

test('a click with Ctrl or Cmd on a row opens its detail in a new tab', async ({ page, context }) => {
  const newTab = context.waitForEvent('page')
  await page.getByRole('table', { name: 'Queries' }).getByText('13:57:58').click({ modifiers: ['ControlOrMeta'] })
  await expect(await newTab).toHaveURL(/#query-3$/)
  await expect(page).not.toHaveURL(/#query/)
})

test('a form under a row gives the focus back to the button that opened it', async ({ page }) => {
  const table = page.getByRole('table', { name: 'Resolvers' })
  const edit = table.getByRole('row', { name: /^Office resolver/ }).getByRole('button', { name: 'Edit' })
  await edit.focus()
  await page.keyboard.press('Enter')
  await table.getByRole('button', { name: 'Discard' }).focus()
  await page.keyboard.press('Enter')
  await expect(table.getByLabel('Address')).toBeHidden()
  await expect(edit).toBeFocused()
})
