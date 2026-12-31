import { expect, test } from './fixtures'

// Each page has an action for an editor, which a viewer does not see. Reloading the page chooses the role again.
const pages = [
  { path: '/', action: 'Pause ad blocking?' },
  { path: '/?why=ads.example.com', action: 'Allow name' },
  { path: '/lookup?name=ads.example.com&client=192.0.2.70', action: 'Allow name' },
  { path: '/blocklists', action: 'Update all now' },
  { path: '/blocklists/tv', action: 'Save' },
  { path: '/allowed-names/names/allow%20cdn.example.net', action: 'Remove name' },
  { path: '/client-groups/tvs', action: 'Save' },
]

for (const { path, action } of pages) {
  test(`a viewer reads ${path}, without what only an editor can do`, async ({ page }) => {
    await page.goto(path)
    const button = page.getByRole('button', { name: action }).first()
    await expect(button).toBeVisible()
    await page.goto(`${path}${path.includes('?') ? '&' : '?'}as=viewer`)
    await expect(page.locator('main h1')).toBeVisible()
    await expect(page.getByText(/^Loading/)).toHaveCount(0)
    await expect(button).toBeHidden()
  })
}

test('an editor reads the upstreams, and an admin changes them', async ({ page }) => {
  await page.goto('/upstreams?as=editor')
  await expect(page.getByText('You can look at this but not change it.')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Add resolver' })).toBeHidden()
  await page.goto('/upstreams?as=admin')
  await expect(page.getByRole('link', { name: 'Add resolver' })).toBeVisible()
})
