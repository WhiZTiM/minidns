import { expect, phone, test } from './fixtures'

test.describe('of the cluster', () => {
  test.use({ start: '/health/cluster' })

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

  test('can be read as a table, which has the period of the address', async ({ page }) => {
    await page.getByRole('button', { name: 'Show as table' }).click()
    const table = page.getByRole('table', { name: 'Measurements of the cluster' })
    await expect(table.getByRole('row')).toHaveCount(145)
    await page.getByRole('combobox', { name: 'Period' }).click()
    await page.getByRole('option', { name: 'Last hour' }).click()
    await expect(page).toHaveURL('/health/cluster?period=1h')
    await expect(table.getByRole('row')).toHaveCount(61)
  })
})

test.describe('of the nodes', () => {
  test('have a row for every node, also for one that does not answer', async ({ page }) => {
    await page.goto('/health')
    await expect(page.getByRole('slider', { name: 'Answer time, pi-1' })).toHaveAttribute('aria-valuetext', / ms, Now$/)
    await expect(page.getByRole('slider', { name: 'CPU, pi-2' })).toHaveAttribute('aria-valuetext', /%, Now$/)
    await expect(page.getByRole('slider', { name: 'CPU, nas-1' })).toHaveAttribute('aria-valuetext', 'No answer, Now')
  })

  test('can be of one node, of more, or of all', async ({ page }) => {
    await page.goto('/health')
    const nodes = page.getByRole('combobox', { name: 'Nodes' })
    const cpu = page.getByRole('slider', { name: 'CPU' })
    await expect(cpu).toHaveCount(3)
    await nodes.click()
    await page.getByRole('option', { name: 'pi-1' }).click()
    await expect(nodes).toHaveText('pi-1')
    await expect(cpu).toHaveCount(1)
    await page.getByRole('option', { name: 'pi-2' }).click()
    await expect(nodes).toHaveText('pi-1, pi-2')
    await expect(cpu).toHaveCount(2)
    await page.reload()
    await expect(cpu).toHaveCount(2)
    await nodes.click()
    await page.getByRole('option', { name: 'All nodes' }).click()
    await expect(cpu).toHaveCount(3)
    await expect(page).toHaveURL('/health')
  })

  test('without any chosen node are of all', async ({ page }) => {
    await page.goto('/health?nodes=pi-2')
    await page.getByRole('combobox', { name: 'Nodes' }).click()
    await page.getByRole('option', { name: 'pi-2' }).click()
    await expect(page.getByRole('combobox', { name: 'Nodes' })).toHaveText('All nodes')
  })

  test('a node that is not in the cluster is no choice', async ({ page }) => {
    await page.goto('/health?nodes=gone')
    await expect(page.getByRole('combobox', { name: 'Nodes' })).toHaveText('All nodes')
  })

  test('every row is equally high, and high enough to see a jump', async ({ page }) => {
    await page.goto('/health')
    const charts = page.getByRole('slider')
    await expect(charts).toHaveCount(24)
    const heights = await charts.evaluateAll((elements) => elements.map((chart) => chart.getBoundingClientRect().height))
    expect(new Set(heights)).toEqual(new Set([68]))
  })

  test('a machine that does not tell its temperature says so', async ({ page }) => {
    await page.goto('/health?state=fine')
    const temperature = page.getByRole('slider', { name: 'Temperature, nas-1' })
    await expect(temperature).toHaveAttribute('aria-valuetext', 'Not known, Now')
  })

  test('can be read as a table', async ({ page }) => {
    await page.goto('/health')
    await page.getByRole('button', { name: 'Show as table' }).click()
    const table = page.getByRole('table', { name: 'Measurements of the nodes' })
    await expect(table.getByRole('columnheader', { name: 'pi-2: CPU' })).toBeAttached()
    await expect(table.getByRole('row')).toHaveCount(145)
  })

  test('the tabs keep the period', async ({ page }) => {
    await page.goto('/health?period=7d')
    await page.getByRole('link', { name: 'Cluster', exact: true }).last().click()
    await expect(page).toHaveURL('/health/cluster?period=7d')
    await expect(page.getByRole('combobox', { name: 'Period' })).toContainText('Last 7 days')
  })

  test('a single server has no tab about a cluster', async ({ page }) => {
    await page.goto('/health?state=fresh')
    await expect(page.getByRole('heading', { name: 'Machine', exact: true })).toBeVisible()
    await expect(page.getByRole('slider', { name: 'CPU' })).toHaveCount(1)
    await expect(page.getByRole('link', { name: 'Cluster', exact: true })).toHaveCount(1)
  })
})

for (const address of ['/health', '/health/cluster']) {
  test(`nothing is wider than a phone: ${address}`, async ({ page }) => {
    await page.setViewportSize(phone)
    await page.goto(address)
    await expect(page.getByRole('slider').first()).toBeVisible()
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
}
