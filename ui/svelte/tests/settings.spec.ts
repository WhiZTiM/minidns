import { expect, phone, test } from './fixtures'

test.describe('settings', () => {
  test.use({ start: '/settings' })

  test('a value is changed under its row', async ({ page }) => {
    await page.getByRole('button', { name: 'Edit Memory for remembered answers' }).click()
    await expect(page.getByText('Needs a restart.')).toBeVisible()
    const value = page.getByLabel('Value for all nodes')
    await value.fill('a lot')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(page.getByText('Type a size such as 96MB, or auto.')).toBeVisible()
    await value.fill('96MB')
    await page.keyboard.press('Enter')
    await expect(value).toHaveCount(0)
    await expect(page.getByRole('row', { name: /^Memory for remembered answers/ })).toContainText('96MB')
  })

  test('the built in value is named and comes back', async ({ page }) => {
    await page.getByRole('button', { name: 'Edit Keep the query log on disk' }).click()
    await page.getByRole('button', { name: 'Use “No”' }).click()
    const row = page.getByRole('row', { name: /^Keep the query log on disk/ })
    await expect(row).toContainText('Built in')
    await page.getByRole('button', { name: 'Undo' }).click()
    await expect(row).toContainText('Set for all nodes')
  })

  test('a node gets a value of its own and gives it up', async ({ page }) => {
    await page.getByRole('button', { name: 'pi-2 uses 16MB' }).click()
    await page.getByRole('button', { name: 'Set for this node, nas-1' }).click()
    await page.getByLabel('Value for nas-1').fill('32MB')
    await page.getByRole('button', { name: 'Save for nas-1' }).click()
    await expect(page.getByText('2 nodes differ', { exact: true })).toBeVisible()
    await page.getByRole('button', { name: 'Use 64MB on pi-2' }).click()
    await expect(page.getByText('nas-1 uses 32MB', { exact: true })).toBeVisible()
  })

  test('another row asks before typed text is lost', async ({ page }) => {
    await page.getByRole('button', { name: 'Edit Memory limit for minidns' }).click()
    await page.getByLabel('Value for all nodes').fill('128MB')
    await page.getByRole('button', { name: 'Edit Time between heartbeats' }).click()
    await expect(page.getByRole('alertdialog')).toContainText('Memory limit for minidns')
  })
})

test('a key is found, and one of config.yaml cannot be edited', async ({ page }) => {
  await page.goto('/settings/keys')
  await page.getByLabel('Search keys').fill('listen')
  await expect(page.getByRole('row', { name: /listen/ })).toHaveCount(2)
  await expect(page.getByRole('button', { name: 'Edit dns.listen' })).toHaveCount(0)
})

test('a single node does not mention nodes', async ({ page }) => {
  await page.goto('/settings?state=fresh')
  await expect(page.getByRole('columnheader', { name: 'Comes from' })).toBeVisible()
  await expect(page.getByRole('columnheader', { name: 'On the nodes' })).toHaveCount(0)
})

test('a viewer has only a password there', async ({ page }) => {
  await page.goto('/settings?as=viewer')
  await page.getByLabel('Password now').fill('old password')
  await page.getByLabel('New password').fill('short')
  await page.keyboard.press('Enter')
  await expect(page.getByText('Use at least 12 characters.')).toBeVisible()
  await page.getByLabel('New password').fill('a longer password')
  await page.keyboard.press('Enter')
  await expect(page.getByText('Your password is changed.')).toBeVisible()
})

test.describe('users', () => {
  test.use({ start: '/settings/users' })

  test('a user is added and deleted', async ({ page }) => {
    await page.getByRole('link', { name: 'Add user' }).click()
    const drawer = page.getByRole('dialog')
    await drawer.getByLabel('Name').fill('mia')
    await drawer.getByLabel('Password', { exact: true }).fill('a long password')
    await drawer.getByRole('radio', { name: 'Editor' }).check()
    await drawer.getByRole('button', { name: 'Add user' }).click()
    await expect(page.getByRole('row', { name: /^mia/ })).toContainText('Editor')
    await page.getByRole('link', { name: 'Edit mia' }).click()
    await drawer.getByRole('button', { name: 'Delete user' }).click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Delete user' }).click()
    await expect(page.getByRole('row', { name: /^mia/ })).toHaveCount(0)
  })

  test('root is taken only after the name is typed, and the last one stays', async ({ page }) => {
    await page.getByRole('link', { name: 'Edit sam' }).click()
    await page.getByRole('radio', { name: 'Admin' }).check()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText('sam stays signed in, as an admin.')
    await dialog.getByLabel('Type sam to confirm').fill('sam')
    await dialog.getByRole('button', { name: 'Take root' }).click()
    await expect(page.getByRole('row', { name: /^sam/ })).toContainText('Admin')
    await page.getByRole('link', { name: 'Edit ada' }).click()
    await expect(page.getByText('You are the only root user')).toBeVisible()
    await expect(page.getByRole('radio')).toHaveCount(0)
  })
})

test('who gives up root loses it at once', async ({ page }) => {
  await page.goto('/settings/users/ada')
  await page.getByRole('radio', { name: 'Viewer' }).check()
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await page.getByLabel('Type ada to confirm').fill('ada')
  await page.getByRole('button', { name: 'Take root' }).click()
  await expect(page.getByText('Only admins and root can see the users.')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Add user' })).toHaveCount(0)
})

test('an admin cannot change root users or make one', async ({ page }) => {
  await page.goto('/settings/users?as=admin')
  await expect(page.getByRole('link', { name: 'Edit lee' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Edit ada' })).toHaveCount(0)
  await page.getByRole('link', { name: 'Add user' }).click()
  await expect(page.getByRole('radio')).toHaveCount(2)
})

test('a token is shown once and can be revoked', async ({ page }) => {
  await page.goto('/settings/tokens')
  await page.getByRole('link', { name: 'Add token' }).click()
  await page.getByLabel('What is it for?').fill('backup script')
  await page.keyboard.press('Enter')
  await expect(page.getByText('mdns_EXAMPLE_')).toBeVisible()
  await page.getByRole('link', { name: 'Users 4' }).click()
  await expect(page.getByRole('alertdialog')).toContainText('the token for backup script')
  await page.getByRole('button', { name: 'Keep editing' }).click()
  await page.getByRole('button', { name: 'I have copied it' }).click()
  await expect(page.getByText('mdns_EXAMPLE_')).toHaveCount(0)
  await page.getByRole('button', { name: 'Revoke backup script' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke token' }).click()
  await expect(page.getByRole('row', { name: /^backup script/ })).toHaveCount(0)
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('a row says that a node differs, and the rest is one tap away', async ({ page }) => {
    await page.goto('/settings')
    const row = page.getByRole('row', { name: /^Memory for remembered answers/ })
    await expect(row).toContainText('Set for all nodes, pi-2 uses 16MB')
    await row.getByRole('button', { name: /^More about/ }).click()
    await expect(row).toContainText('auto')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
})

test('the values of the nodes can be read on a tablet', async ({ page }) => {
  await page.setViewportSize({ width: 768, height: 900 })
  await page.goto('/settings?nodes=dns.cache.size')
  const table = page.getByRole('table', { name: 'On each node' })
  const row = await table.getByRole('row', { name: /^pi-2/ }).boundingBox()
  expect(row!.height).toBeLessThan(60)
})
