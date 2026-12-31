import { expect, phone, test } from './fixtures'

test.use({ start: '/' })

const pause = { name: 'Pause ad blocking?' }

test('the page starts with the numbers, and lists neither problems nor nodes', async ({ page }) => {
  await expect(page.getByRole('heading', { name: 'Dashboard', level: 1 })).toHaveCount(1)
  const main = page.getByRole('main')
  await expect(main.getByRole('link', { name: '48,210' })).toBeVisible()
  await expect(main.getByText('These numbers cover pi-1 and pi-2 only.')).toBeVisible()
  await expect(main.getByText('Needs attention')).toHaveCount(0)
  await expect(main.getByText('Is a site not loading?')).toHaveCount(0)
  await expect(main.getByRole('table', { name: 'Nodes' })).toHaveCount(0)
})

test('the button to pause stands at the end of the row of the selects', async ({ page }) => {
  const [select, button, figure] = [
    await page.getByRole('combobox', { name: 'Node' }).boundingBox(),
    await page.getByRole('button', pause).boundingBox(),
    await page.getByRole('link', { name: '48,210' }).boundingBox(),
  ]
  expect(button!.x).toBeGreaterThan(select!.x + select!.width)
  expect(Math.abs(button!.y - select!.y)).toBeLessThan(4)
  expect(button!.y + button!.height).toBeLessThan(figure!.y)
})

test('a drawer pauses blocking, and one click resumes it', async ({ page }) => {
  await expect(page.getByRole('link', { name: '48,210' })).toBeVisible()
  // Safari gives a button no focus on a click.
  await page.getByRole('button', pause).focus()
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\?pause=1$/)
  const drawer = page.getByRole('dialog', pause)
  await expect(drawer.getByText('Nothing is blocked for any device during the pause.')).toBeVisible()
  await expect(drawer.getByText('3 names were blocked for this device, Office laptop')).toBeVisible()
  await drawer.getByRole('group', { name: 'Pause for' }).getByRole('button', { name: '5 min' }).click()

  await expect(drawer).toHaveCount(0)
  await expect(page).toHaveURL(/\/$/)
  const resume = page.getByRole('main').getByRole('button', { name: 'Resume ad blocking' })
  await expect(resume).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('button', pause)).toBeFocused()
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

test('"Why?" opens over the drawer, and Back returns to it', async ({ page }) => {
  await page.getByRole('button', pause).click()
  await page.getByRole('dialog', pause).getByRole('button', { name: 'Why? ads.example.com' }).click()
  await expect(page.getByRole('dialog', { name: 'ads.example.com' })).toBeVisible()
  await expect(page.getByRole('dialog', pause)).toHaveCount(0)
  await page.goBack()
  await expect(page.getByRole('dialog', pause)).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page).toHaveURL(/\/$/)
})

test('the drawer has an address, and closing it leaves the dashboard', async ({ page }) => {
  await page.goto('/?pause=1')
  await page.getByRole('dialog', pause).getByRole('button', { name: 'Close' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page).toHaveURL(/\/$/)
})

test('a device with nothing blocked is told so', async ({ page }) => {
  await page.goto('/?state=fine&pause=1')
  await expect(page.getByRole('dialog', pause).getByText('minidns is probably not the cause.')).toBeVisible()
})

test('a viewer cannot pause', async ({ page }) => {
  await page.goto('/?as=viewer&pause=1')
  await expect(page.getByRole('link', { name: '48,210' })).toBeVisible()
  await expect(page.getByRole('button', pause)).toHaveCount(0)
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

test('blocking can be paused when the numbers do not load', async ({ page }) => {
  await page.goto('/?state=failed')
  await expect(page.getByText('The numbers could not be loaded.')).toBeVisible()
  await expect(page.getByRole('button', pause)).toBeVisible()
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('the button to pause is below the selects, and nothing scrolls sideways', async ({ page }) => {
    const [select, button] = [
      await page.getByRole('combobox', { name: 'Node' }).boundingBox(),
      await page.getByRole('button', pause).boundingBox(),
    ]
    expect(button!.y).toBeGreaterThan(select!.y + select!.height)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(phone.width)
  })
})
