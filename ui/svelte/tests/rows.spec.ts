import { expect, phone, test } from './fixtures'

const tables = [
  '/query-log',
  '/lookup?name=nas.home.example.com',
  '/local-dns',
  '/local-dns/home.example.com',
  '/local-dns/home.example.com?state=records',
  '/local-dns/home.example.com?state=conflicts',
  '/client-groups',
  '/upstreams',
  '/upstreams?state=down',
  '/upstreams?state=node',
  '/upstreams?state=only-router',
  '/upstreams/rules',
  '/blocklists',
  '/blocklists?state=shrunk',
  '/allowed-names',
  '/allowed-names/blocked',
  '/cluster',
  '/cluster?state=quarantined',
  '/cluster?state=no-primary',
  '/cluster/health',
  '/cluster/health?state=watching',
  '/cluster/health?state=safe-mode',
  '/cluster/health?state=safe-mode-failing',
  '/cluster/charts',
  '/cluster/conflicts',
  '/cluster/conflicts?state=conflicts',
  '/settings',
  '/settings?state=conflicts',
  '/settings/keys',
  '/settings/keys?state=conflicts',
  '/settings/users',
  '/settings/tokens',
]

for (const address of tables) {
  test(`every closed row is equally high: ${address}`, async ({ page }) => {
    await page.goto(address)
    const rows = page.locator('main tr[data-row-key]')
    await expect(rows.first()).toBeAttached()
    // The tables that are closed at first, under "Advanced".
    if (address.startsWith('/cluster?') || address === '/cluster') await page.locator('main summary').click()

    // Without the line under it, which the last row leaves to the frame.
    const getOtherHeights = () =>
      rows.evaluateAll((elements) =>
        elements
          .map((row) => ({ height: row.firstElementChild!.clientHeight, text: row.textContent }))
          .filter(({ height }) => height !== 35),
      )
    for (const width of [1280, 1024]) {
      await page.setViewportSize({ width, height: 800 })
      await expect.poll(getOtherHeights, `${width} px wide`).toEqual([])
    }
    await page.getByRole('button', { name: 'Collapse navigation' }).click()
    await expect.poll(getOtherHeights, 'with the navigation collapsed').toEqual([])
  })
}

test.describe('the arrow in a row', () => {
  test.use({ start: '/blocklists' })

  test('it opens the row with the mouse, and not its drawer', async ({ page }) => {
    const arrow = page.getByRole('button', { name: 'More about Trackers' })
    const reason = page.getByRole('cell', { name: 'lists.example.org cannot be found.' })
    await expect(arrow).toHaveAttribute('aria-expanded', 'false')
    await expect(reason).toBeHidden()
    await arrow.click()
    await expect(arrow).toHaveAttribute('aria-expanded', 'true')
    await expect(reason).toBeVisible()

    // The words beside it are part of the target.
    await page.getByRole('row', { name: /^Trackers/ }).getByText('Last updated 9 days ago').click()
    await expect(arrow).toHaveAttribute('aria-expanded', 'false')
    await expect(reason).toBeHidden()
    await expect(page).toHaveURL(/\/blocklists$/)
  })

  test('it opens the row with the keyboard, right after the link to the drawer', async ({ page, browserName }) => {
    const arrow = page.getByRole('button', { name: 'More about Trackers' })
    await page.getByRole('link', { name: 'Trackers' }).focus()
    // Safari goes to links with Option and Tab only.
    await page.keyboard.press(browserName === 'webkit' ? 'Alt+Tab' : 'Tab')
    await expect(arrow).toBeFocused()
    await page.keyboard.press('Enter')
    await expect(arrow).toHaveAttribute('aria-expanded', 'true')
    await page.keyboard.press('Space')
    await expect(arrow).toHaveAttribute('aria-expanded', 'false')
    await expect(page.getByRole('dialog')).toHaveCount(0)
  })

  test('the rest of the row opens the drawer, and only a row with more to show has an arrow', async ({ page }) => {
    await expect(page.locator('main').getByRole('button', { name: /^More about/ })).toHaveCount(1)
    await page.getByRole('row', { name: /^Trackers/ }).getByText('61,900').click()
    await expect(page.getByRole('dialog', { name: 'Trackers' })).toBeVisible()
  })

  test.describe('on a phone', () => {
    test.use({ viewport: phone })

    test('it is the only button that opens the row', async ({ page }) => {
      const arrow = page.getByRole('button', { name: 'More about Trackers' })
      await arrow.click()
      await expect(page.getByRole('cell', { name: 'lists.example.org cannot be found.' })).toBeVisible()
      await expect(arrow).toHaveCount(1)
      await expect(page.getByRole('dialog')).toHaveCount(0)
    })
  })
})
