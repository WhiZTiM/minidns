import { expect, phone, test } from './fixtures'

test.describe('settings', () => {
  test.use({ start: '/settings' })

  test('a value is changed in the drawer of its row, which has the focus after that', async ({ page }) => {
    const row = page.getByRole('row', { name: /^Memory for remembered answers/ })
    await row.getByText('64MB', { exact: true }).click()
    await expect(page).toHaveURL(/\/settings\?edit=dns\.cache\.size$/)
    await expect(page.getByText('Needs a restart.')).toBeVisible()
    const value = page.getByLabel('Value for all nodes', { exact: true })
    await value.fill('a lot')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(page.getByText('Type a size such as 96MB, or auto.')).toBeVisible()
    await expect(value).toBeFocused()
    await value.fill('96MB')
    await page.keyboard.press('Enter')
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await expect(row).toContainText('96MB')
    await expect(row.getByRole('link')).toBeFocused()
  })

  test('the built in value is named and comes back', async ({ page }) => {
    await page.getByRole('link', { name: 'Keep the query log on disk' }).click()
    await page.getByRole('button', { name: 'Use “No”' }).click()
    const row = page.getByRole('row', { name: /^Keep the query log on disk/ })
    await expect(row).toContainText('Built in')
    await page.getByRole('button', { name: 'Undo' }).click()
    await expect(row).toContainText('Set for all nodes')
  })

  test('nodes get and give up a value of their own in the same drawer', async ({ page }) => {
    const row = page.getByRole('row', { name: /^Memory for remembered answers/ })
    await row.getByRole('link').click()
    await page.getByRole('button', { name: 'Set for this node, nas-1' }).click()
    const own = page.getByLabel('Value for nas-1')
    await expect(own).toBeFocused()
    await own.fill('a lot')
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(own).toHaveAttribute('aria-invalid', 'true')
    await own.fill('32MB')
    await page.getByRole('button', { name: 'Use the value for all nodes on pi-2' }).click()
    await expect(page.getByRole('button', { name: 'Set for this node, pi-2' })).toBeFocused()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(row).toContainText('nas-1 uses 32MB')
    await expect(row).toContainText('64MB')
  })

  test('changes are asked about, and Back closes the drawer', async ({ page }) => {
    await page.getByRole('link', { name: 'Memory limit for minidns' }).click()
    await page.reload()
    await page.getByLabel('Value for all nodes', { exact: true }).fill('128MB')
    await page.goBack()
    const question = page.getByRole('alertdialog')
    await expect(question).toContainText('Memory limit for minidns')
    await question.getByRole('button', { name: 'Discard changes' }).click()
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await expect(page).toHaveURL(/\/settings$/)
  })
})

test('saving without a change only closes the drawer', async ({ page }) => {
  for (const path of ['/settings?edit=dns.block.response', '/settings/users/lee', '/blocklists/ads', '/upstreams/rules/kids']) {
    await page.goto(path)
    const drawer = page.getByRole('dialog')
    await drawer.getByRole('button', { name: /^Save/ }).click()
    await expect(drawer).toHaveCount(0)
    await expect(page.getByText(/^Saved/)).toHaveCount(0)
  }
})

test('links of other pages open the drawer, and its row has the focus after closing', async ({ page }) => {
  for (const query of ['nodes=dns.cache.size', 'edit=dns.cache.size&value=96MB']) {
    await page.goto(`/settings?${query}`)
    const drawer = page.getByRole('dialog', { name: 'Memory for remembered answers' })
    await expect(drawer.getByLabel('Value for pi-2')).toHaveValue('16MB')
    await page.keyboard.press('Escape')
    if (query.includes('value')) await page.getByRole('button', { name: 'Discard changes' }).click()
    await expect(page).toHaveURL(/\/settings$/)
    await expect(page.getByRole('link', { name: 'Memory for remembered answers' })).toBeFocused()
  }
  await page.goto('/settings?edit=nothing')
  await expect(page.getByRole('dialog', { name: 'There is no such setting' })).toBeVisible()
})

test('a key is found, and one of config.yaml is only shown', async ({ page }) => {
  await page.goto('/settings/keys')
  await page.getByLabel('Search keys').fill('listen')
  await expect(page.getByRole('row', { name: /listen/ })).toHaveCount(2)
  await page.getByRole('link', { name: 'dns.listen' }).click()
  const drawer = page.getByRole('dialog', { name: 'dns.listen' })
  await expect(drawer).toContainText('config.yaml, read only')
  await expect(drawer.getByRole('textbox')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page).toHaveURL(/\/settings\/keys\?search=listen$/)
})

test('a single node does not mention nodes', async ({ page }) => {
  await page.goto('/settings?state=fresh')
  await expect(page.getByRole('columnheader', { name: 'Comes from' })).toBeVisible()
  await expect(page.getByRole('columnheader', { name: 'On the nodes' })).toHaveCount(0)
})

test('a viewer has only a password there', async ({ page }) => {
  await page.goto('/settings?as=viewer')
  await expect(page.getByRole('table')).toHaveCount(0)
  await page.getByRole('link', { name: 'Change your password' }).click()
  await expect(page).toHaveURL(/\/settings\/password$/)
  await page.getByLabel('Password now').fill('old password')
  await page.getByLabel('New password').fill('short')
  await page.keyboard.press('Enter')
  await expect(page.getByText('Use at least 12 characters.')).toBeVisible()
  await page.getByLabel('New password').fill('a longer password')
  await page.keyboard.press('Enter')
  await expect(page.getByText('Your password is changed.')).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)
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
    await page.getByRole('row', { name: /^mia/ }).getByRole('link').click()
    await drawer.getByRole('button', { name: 'Delete user' }).click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Delete user' }).click()
    await expect(page.getByRole('row', { name: /^mia/ })).toHaveCount(0)
  })

  test('root is taken only after the name is typed, and the last one stays', async ({ page }) => {
    await page.getByRole('row', { name: /^sam/ }).getByRole('link').click()
    await page.getByRole('radio', { name: 'Admin' }).check()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText('sam stays signed in, as an admin.')
    await dialog.getByLabel('Type sam to confirm').fill('sam')
    await dialog.getByRole('button', { name: 'Take root' }).click()
    await expect(page.getByRole('row', { name: /^sam/ })).toContainText('Admin')
    await page.getByRole('row', { name: /^ada/ }).getByRole('link').click()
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
  await page.getByRole('link', { name: 'ada' }).click()
  const drawer = page.getByRole('dialog', { name: 'ada' })
  await expect(drawer).toContainText('Only root can change an admin or a root user.')
  await expect(drawer.getByRole('radio')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('link', { name: 'ada' })).toBeFocused()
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
  await page.getByRole('link', { name: 'backup script' }).click()
  await expect(page).toHaveURL(/\/settings\/tokens\/\d+$/)
  await page.getByRole('dialog').getByRole('button', { name: 'Revoke token' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke token' }).click()
  await expect(page.getByRole('row', { name: /^backup script/ })).toHaveCount(0)
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  test('a row says that a node differs, and the rest is one tap away', async ({ page }) => {
    await page.goto('/settings')
    const row = page.getByRole('row', { name: /^Memory for remembered answers/ })
    await expect(row).toContainText('Set for all nodes, pi-2 uses 16MB')
    await row.click()
    await expect(page.getByRole('dialog')).toContainText('auto')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
  })
})
