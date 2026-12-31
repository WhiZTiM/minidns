import { expect, phone, test } from './fixtures'

test.use({ start: '/upstreams' })

test('a rule without a domain is refused, and a complete one is added', async ({ page }) => {
  await page.getByRole('link', { name: /^Routing rules/ }).click()
  await page.getByRole('link', { name: 'Add rule' }).click()
  const drawer = page.getByRole('dialog', { name: 'Add a routing rule' })
  await drawer.getByRole('button', { name: 'Add rule' }).click()
  const domain = drawer.getByLabel('Domain', { exact: true })
  await expect(domain).toBeFocused()
  await domain.fill('lab.example.com')
  await drawer.getByRole('button', { name: 'Add rule' }).click()
  await expect(drawer).toBeHidden()
  await expect(page.getByRole('row', { name: /^lab\.example\.com/ })).toBeVisible()
})

test('a resolver with a host name needs an address to start with', async ({ page }) => {
  await page.getByRole('link', { name: 'Add resolver' }).click()
  const drawer = page.getByRole('dialog', { name: 'Add a resolver' })
  await drawer.getByLabel('Name', { exact: true }).fill('Resolver D')
  await drawer.getByLabel('Address', { exact: true }).fill('https://dns.example.org/dns-query')
  await expect(drawer.getByLabel('DNS over HTTPS')).toBeChecked()
  await drawer.getByRole('button', { name: 'Add resolver' }).click()
  const start = drawer.getByLabel('IP address of dns.example.org')
  await expect(start).toBeFocused()
  await start.fill('192.0.2.54')
  await drawer.getByRole('button', { name: 'Add resolver' }).click()
  await expect(drawer).toBeHidden()
  await expect(page.getByRole('row', { name: /^Resolver D/ })).toBeVisible()
})

test('the last resolver of a group that is used is not deleted', async ({ page }) => {
  await page.getByRole('link', { name: 'Filtering' }).click()
  await page.getByRole('button', { name: 'Delete resolver' }).click()
  await expect(page.getByRole('alertdialog', { name: /is the only resolver/ })).toBeVisible()
})

test('nor is it moved to another group', async ({ page }) => {
  await page.getByRole('link', { name: 'Office resolver' }).click()
  const drawer = page.getByRole('dialog', { name: 'Office resolver' })
  await drawer.getByRole('combobox', { name: 'Group' }).click()
  await page.getByRole('option', { name: 'Default' }).click()
  await drawer.getByRole('button', { name: 'Save resolver' }).click()
  await expect(drawer.getByText(/It is the only resolver in Office VPN/)).toBeVisible()
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  for (const path of ['/upstreams', '/upstreams/rules', '/upstreams?state=watching']) {
    test(`nothing scrolls sideways on ${path}`, async ({ page }) => {
      await page.goto(path)
      await expect(page.getByRole('table').first()).toBeVisible()
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
    })
  }
})
