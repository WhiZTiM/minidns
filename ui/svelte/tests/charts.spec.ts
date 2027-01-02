import type { Page } from '@playwright/test'
import { expect, phone, test } from './fixtures'

// The name of a node in the legend under the CPU.
function findInLegend(page: Page, name: string) {
  const chart = page.locator('.chart').filter({ has: page.getByRole('heading', { name: 'CPU' }) })
  return chart.getByRole('listitem').filter({ hasText: name })
}

test.describe('of the cluster', () => {
  test.use({ start: '/health/cluster' })

  test('the arrow keys read the same moment in every chart', async ({ page }) => {
    const changes = page.getByRole('slider', { name: 'Changes' })
    const role = page.getByRole('slider', { name: 'Node, pi-1' })
    await expect(changes).toHaveAttribute('aria-valuetext', 'Made 1, Missing on pi-2 0, Missing on nas-1 1, Now')
    await changes.press('ArrowLeft')
    await expect(changes).toHaveAttribute('aria-valuetext', /^Made 0, .*, \d\d:\d\d$/)
    const moment = (await changes.getAttribute('aria-valuetext'))!.slice(-5)
    await expect(role).toHaveAttribute('aria-valuetext', `Primary, ${moment}`)
    await changes.blur()
    await expect(role).toHaveAttribute('aria-valuetext', 'Primary, Now')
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
  test('have a line for every node, and say when one does not answer', async ({ page }) => {
    await page.goto('/health')
    const cpu = page.getByRole('slider', { name: 'CPU' })
    await expect(cpu).toHaveAttribute('aria-valuetext', /^pi-1 [\d.]+%, pi-2 [\d.]+%, nas-1 No answer, Now$/)
    await expect(cpu.locator('.line')).toHaveCount(3)
  })

  test('a node keeps its colour when others are hidden', async ({ page }) => {
    await page.goto('/health')
    const swatch = findInLegend(page, 'pi-2').locator('i')
    const color = await swatch.evaluate((element) => getComputedStyle(element).backgroundColor)
    await page.goto('/health?nodes=pi-2')
    await expect(findInLegend(page, 'pi-1')).toHaveCount(0)
    await expect(swatch).toHaveCSS('background-color', color)
  })

  test('a node that is clicked in a legend stays clear until it is clicked again', async ({ page }) => {
    await page.goto('/health')
    const first = findInLegend(page, 'pi-1').getByRole('button')
    const second = findInLegend(page, 'pi-2').getByRole('button')
    const faded = page.getByRole('slider', { name: 'Free disk space' }).locator('.faded')
    await first.click()
    await page.getByRole('heading', { name: 'Health' }).hover()
    await expect(first).toHaveAttribute('aria-pressed', 'true')
    await expect(faded).toHaveCount(2)
    await second.click()
    await expect(first).toHaveAttribute('aria-pressed', 'false')
    await expect(faded).toHaveCount(2)
    await second.click()
    await expect(second).toHaveAttribute('aria-pressed', 'false')
    await expect(faded).toHaveCount(0)
    await first.press('Enter')
    await expect(faded).toHaveCount(2)
    await page.reload()
    await expect(first).toHaveAttribute('aria-pressed', 'false')
    await expect(faded).toHaveCount(0)
  })

  test('pointing at a node in a legend fades the others in every chart', async ({ page }) => {
    await page.goto('/health')
    await findInLegend(page, 'pi-1').hover()
    await expect(page.getByRole('slider', { name: 'CPU' }).locator('.faded')).toHaveCount(2)
    await page.getByRole('heading', { name: 'Health' }).hover()
    await expect(page.locator('.faded')).toHaveCount(0)
  })

  test('can be of one node, of more, or of all', async ({ page }) => {
    await page.goto('/health')
    const nodes = page.getByRole('combobox', { name: 'Nodes' })
    const cpu = page.getByRole('slider', { name: 'CPU' }).locator('.line')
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

  test('a machine that does not tell its temperature says so', async ({ page }) => {
    await page.goto('/health?state=fine')
    const temperature = page.getByRole('slider', { name: 'Temperature' })
    await expect(temperature).toHaveAttribute('aria-valuetext', /nas-1 Not known, Now$/)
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
    await page.getByRole('navigation', { name: 'Sections' }).getByRole('link', { name: 'Cluster' }).click()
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
    await expect(page.getByRole('slider')).not.toHaveCount(0)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
}
