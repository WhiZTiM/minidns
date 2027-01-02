import { expect, phone, test } from './fixtures'

test.describe('of the cluster', () => {
  test.use({ start: '/cluster/charts' })

  test('say which node is behind, and lead to the charts of one node', async ({ page }) => {
    await expect(page.getByRole('heading', { name: 'nas-1 is 1 change behind.' })).toBeVisible()
    await expect(page.getByRole('row', { name: /^nas-1/ })).toContainText('No answer')
    await page.getByRole('link', { name: 'pi-1' }).click()
    await expect(page).toHaveURL('/cluster/charts?node=pi-1')
    await expect(page.getByRole('heading', { name: 'pi-1 has plenty of room.' })).toBeVisible()
    await page.goBack()
    await expect(page.getByRole('heading', { name: 'Who was primary' })).toBeVisible()
  })

  test('the arrow keys read the same moment in every chart', async ({ page }) => {
    const made = page.getByRole('slider', { name: 'Made' })
    const link = page.getByRole('slider', { name: 'pi-1 to pi-2' })
    await expect(made).toHaveAttribute('aria-valuetext', '1 change, Now')
    await made.press('ArrowLeft')
    await expect(made).toHaveAttribute('aria-valuetext', /^0 changes, \d\d:\d\d$/)
    const moment = (await made.getAttribute('aria-valuetext'))!.slice(-5)
    await expect(link).toHaveAttribute('aria-valuetext', new RegExp(`ms, ${moment}$`))
    await made.blur()
    await expect(link).toHaveAttribute('aria-valuetext', / ms, Now$/)
  })

  test('pointing at what happened shows that moment', async ({ page }) => {
    await page.getByRole('row', { name: /pi-1 restarted/ }).hover()
    await expect(page.getByRole('slider', { name: 'pi-2', exact: true })).toHaveAttribute('aria-valuetext', /^Primary, /)
    await expect(page.getByRole('slider', { name: 'pi-1', exact: true })).toHaveAttribute('aria-valuetext', /^No answer, /)
  })

  test('can be read as a table, which has the period of the address', async ({ page }) => {
    await page.getByRole('button', { name: 'Show as table' }).click()
    const table = page.getByRole('table', { name: 'Measurements of the cluster' })
    await expect(table.getByRole('row')).toHaveCount(145)
    await page.getByRole('combobox', { name: 'Period' }).click()
    await page.getByRole('option', { name: 'Last hour' }).click()
    await expect(page).toHaveURL('/cluster/charts?period=1h')
    await expect(table.getByRole('row')).toHaveCount(61)
  })
})

test('a node that does not answer has no charts', async ({ page }) => {
  await page.goto('/cluster/charts?node=nas-1')
  await expect(page.getByRole('heading', { name: 'nas-1 does not answer.' })).toBeVisible()
  await expect(page.getByRole('slider')).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Show as table' })).toHaveCount(0)
})

test('a machine that does not tell its temperature has no chart of it', async ({ page }) => {
  await page.goto('/cluster/charts?node=nas-1&state=fine')
  await expect(page.getByRole('slider', { name: 'CPU' })).toBeVisible()
  await expect(page.getByRole('slider', { name: 'Temperature' })).toHaveCount(0)
})

test('a single node has its own charts at once', async ({ page }) => {
  await page.goto('/cluster/charts?state=fresh')
  await expect(page.getByRole('slider', { name: 'CPU' })).toBeVisible()
  await expect(page.getByRole('combobox', { name: 'Node' })).toHaveCount(0)
})

for (const address of ['/cluster/charts', '/cluster/charts?node=pi-1']) {
  test(`nothing is wider than a phone: ${address}`, async ({ page }) => {
    await page.setViewportSize(phone)
    await page.goto(address)
    await expect(page.getByRole('slider').first()).toBeVisible()
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
}
