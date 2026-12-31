import { expect, phone, test } from './fixtures'

const password = 'correct horse battery'

test.use({ start: '/setup', viewport: phone })

test('setup leads to the dashboard, which waits for the first query', async ({ page }) => {
  await page.getByLabel('Setup code').fill('ab12cd34')
  await page.getByLabel('User name').fill('ada')
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Create user and continue' }).click()

  await expect(page.getByRole('heading', { name: /^Who should minidns ask/ })).toBeVisible()
  await expect(page.getByRole('navigation')).toHaveCount(0)
  await page.getByRole('button', { name: 'Continue' }).click()
  await page.getByRole('button', { name: 'Finish setup' }).click()

  await expect(page.getByRole('heading', { name: 'DNS is ready. No queries have arrived yet.' })).toBeFocused()
  await expect(page.getByRole('heading', { name: 'DNS is working. The first query has arrived.' })).toBeFocused()
  const [first, second] = [
    await page.getByRole('button', { name: 'Open the dashboard' }).boundingBox(),
    await page.getByRole('link', { name: 'Open the query log' }).boundingBox(),
  ]
  expect(second!.y).toBeGreaterThan(first!.y + first!.height)
  expect(second!.width).toBe(first!.width)
  await page.getByRole('button', { name: 'Open the dashboard' }).click()
  await expect(page.getByRole('heading', { name: 'Dashboard', level: 1 })).toBeFocused()
  await expect(page.getByRole('region', { name: 'Activity' })).toBeVisible()
})

test('the password is kept nowhere', async ({ page }) => {
  const logged: string[] = []
  page.on('console', (message) => logged.push(message.text()))
  page.on('request', (request) => logged.push(request.url(), request.postData() ?? ''))
  await page.getByLabel('Setup code').fill('ab12cd34')
  await page.getByLabel('User name').fill('ada')
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Create user and continue' }).click()
  await expect(page).toHaveURL(/\/setup\/resolver$/)
  const kept = await page.evaluate(() =>
    JSON.stringify([{ ...localStorage }, { ...sessionStorage }, document.cookie, history.state, location.href]),
  )
  expect(`${kept}${logged.join()}`).not.toContain(password.split(' ')[0])
  expect(await page.content()).not.toContain(password)
  await page.goBack()
  await expect(page.getByLabel('Password')).toHaveCount(0)
})

test('a wrong code and a short password are refused beside their fields', async ({ page }) => {
  await page.getByLabel('Setup code').fill('K7QD-M2XP')
  await page.getByLabel('User name').fill('ada')
  await page.getByLabel('Password').fill('short')
  await page.getByRole('button', { name: 'Create user and continue' }).click()
  await expect(page.getByLabel('Setup code')).toBeFocused()
  await expect(page.getByLabel('Setup code')).toHaveAccessibleDescription(/This is not the setup code/)
  await expect(page.getByLabel('Password')).toHaveAccessibleDescription(/Use at least 12 characters/)
})

test('a server joins a cluster instead', async ({ page }) => {
  await page.getByRole('link', { name: 'Add this one to it' }).click()
  await page.getByLabel('Setup code').fill('ab12cd34')
  await page.getByRole('button', { name: 'Continue' }).click()
  await expect(page.getByRole('listitem').filter({ hasText: 'Waiting for your cluster' })).toBeVisible()
})

test('minidns says when every query comes from the router', async ({ page }) => {
  await page.goto('/?state=only-router')
  await expect(page.getByRole('heading', { name: /every query comes from your router/ })).toBeVisible()
  await page.getByText('How to change the DNS server in a router').click()
  await expect(page.getByText(/DHCP/).last()).toBeVisible()
})

test('a resolver that does not answer is taken only after a warning, and Back shows what was chosen', async ({ page }) => {
  await page.goto('/setup/resolver')
  await page.getByLabel('My own').check()
  const address = page.getByLabel('Address', { exact: true })
  await address.fill('hello')
  await page.getByRole('button', { name: 'Continue' }).click()
  await expect(address).toHaveAccessibleDescription(/Type an IP address/)
  await address.fill('192.0.2.99')
  await page.getByRole('button', { name: 'Continue' }).click()
  await expect(page.getByText('With it, no site would open.')).toBeVisible()
  await page.getByRole('button', { name: 'Use it anyway' }).click()
  await page.getByRole('button', { name: 'Back' }).click()
  await expect(address).toHaveValue('192.0.2.99')
})
