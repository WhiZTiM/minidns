import { expect, phone, test } from './fixtures'

test.describe('with three nodes', () => {
  test.use({ start: '/cluster' })

  test('a node is removed only after its name is typed', async ({ page }) => {
    await page.getByRole('row', { name: /^nas-1/ }).getByText('No answer').click()
    await page.getByRole('button', { name: 'Remove from the cluster' }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText('192.0.2.4')
    await expect(dialog.getByRole('button', { name: 'Cancel' })).toBeFocused()
    await expect(dialog.getByRole('button', { name: 'Remove node' })).toBeDisabled()
    await dialog.getByLabel('Type nas-1 to confirm').fill('nas-1')
    await dialog.getByRole('button', { name: 'Remove node' }).click()
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await expect(page.getByRole('row', { name: /^nas-1/ })).toHaveCount(0)
    await expect(page.getByRole('button', { name: 'Trackers list is 9 days old' })).toBeVisible()
  })

  test('another node is preferred, and changes wait meanwhile', async ({ page }) => {
    const prefer = page.getByRole('button', { name: 'Prefer this node as primary' })
    await page.getByRole('link', { name: 'nas-1' }).click()
    await expect(prefer).toBeDisabled()
    await expect(prefer).toHaveAccessibleDescription('It cannot be reached.')
    await page.keyboard.press('Escape')
    await page.getByRole('link', { name: 'pi-2' }).click()
    await prefer.click()
    await expect(prefer).toHaveAccessibleDescription('The cluster is choosing a primary.')
    await expect(page.getByRole('dialog').getByText('pi-2 is preferred as primary now.')).toBeVisible()
    await expect(page.getByText('The cluster is choosing a primary. Changes')).toBeVisible()
  })

  test('removing the primary, on its own page, says who goes on', async ({ page }) => {
    await page.getByRole('link', { name: 'pi-1' }).click()
    await page.getByRole('button', { name: 'Remove from the cluster' }).focus()
    await page.keyboard.press('Enter')
    await expect(page.getByRole('alertdialog')).toContainText('It is the primary. pi-2 takes over')
    await page.keyboard.press('Escape')
    await expect(page.getByRole('button', { name: 'Remove from the cluster' })).toBeFocused()
    await page.keyboard.press('Escape')
    await page.getByRole('link', { name: 'pi-2' }).click()
    await page.getByRole('button', { name: 'Remove from the cluster' }).click()
    await expect(page.getByRole('alertdialog')).toContainText('open pi-1 at 192.0.2.1')
  })

  test('the drawer of a node has an address, and its row has the focus after closing', async ({ page }) => {
    const drawer = page.getByRole('dialog', { name: 'pi-2' })
    await page.getByRole('link', { name: 'pi-2' }).focus()
    await page.keyboard.press('Enter')
    await expect(page).toHaveURL(/\/cluster\/nodes\/pi-2$/)
    await expect(drawer).toContainText('192.0.2.2')
    await page.keyboard.press('Escape')
    await expect(page.getByRole('link', { name: 'pi-2' })).toBeFocused()
    await page.goto('/cluster/nodes/pi-2')
    await expect(drawer).toBeVisible()
    await page.goBack()
    await expect(drawer).toBeHidden()
  })

  test('a node is only offered places that have a free weight', async ({ page }) => {
    await page.getByText('Advanced').click()
    await page.getByRole('link', { name: 'Change weights' }).click()
    const drawer = page.getByRole('dialog')
    await drawer.getByLabel('pi-1').fill('3')
    await drawer.getByLabel('pi-2').fill('2')
    await drawer.getByLabel('nas-1').fill('1')
    await drawer.getByRole('button', { name: 'Save weights' }).click()
    await expect(drawer).toHaveCount(0)
    await page.getByRole('link', { name: 'Add node' }).click()
    await expect(page.getByText('No weight is free for another node.')).toBeVisible()
  })

  test('new weights say first which node becomes the primary', async ({ page }) => {
    await page.getByText('Advanced').click()
    await page.getByRole('link', { name: 'Change weights' }).click()
    const drawer = page.getByRole('dialog')
    await expect(drawer.getByText('pi-1 stays the primary.')).toBeVisible()
    await drawer.getByLabel('pi-2').fill('300')
    await expect(drawer.getByText('pi-2 becomes the primary.')).toBeVisible()
    await drawer.getByRole('button', { name: 'Save weights' }).click()
    await expect(drawer).toHaveCount(0)
    await expect(page).toHaveURL(/\/cluster$/)
  })

  test('a node is added in steps', async ({ page }) => {
    test.setTimeout(20_000)
    await page.getByRole('link', { name: 'Add node' }).click()
    await page.getByLabel('Address of the new node').fill('nowhere')
    await page.getByRole('button', { name: 'Add node' }).click()
    await expect(page.getByText('Type an address such as 192.0.2.5.')).toBeVisible()
    await page.getByLabel('Address of the new node').fill('192.0.2.5')
    await page.keyboard.press('Enter')
    const drawer = page.getByRole('dialog', { name: 'Add a node' })
    await expect(drawer.getByText('You can close this and go on.')).toBeVisible()
    await expect(drawer.getByText('answers DNS now.')).toBeVisible({ timeout: 12_000 })
    await drawer.getByRole('button', { name: 'Close' }).last().click()
    await expect(page).toHaveURL(/\/cluster$/)
    await expect(page.getByRole('row', { name: /^pi-4/ })).toBeVisible()
  })

  test('a node is added further after the drawer is closed, and the list shows it', async ({ page }) => {
    test.setTimeout(20_000)
    await page.getByRole('link', { name: 'Add node' }).click()
    await page.getByLabel('Address of the new node').fill('192.0.2.5')
    await page.keyboard.press('Enter')
    const drawer = page.getByRole('dialog', { name: 'Add a node' })
    await expect(drawer.getByText('You can close this and go on.')).toBeVisible()
    await page.keyboard.press('Escape')
    const row = page.getByRole('row', { name: /^192\.0\.2\.5/ })
    await expect(row).toContainText('Being added')
    await row.click()
    await expect(drawer.getByRole('list')).toContainText('Reach 192.0.2.5')
    await page.keyboard.press('Escape')
    await expect(page.getByRole('row', { name: /^pi-4/ })).toBeVisible({ timeout: 12_000 })
    await expect(row).toHaveCount(0)
    await expect(page.getByText('192.0.2.5 answers DNS now.')).toBeVisible()
  })

  test('an address that was typed is not lost without a question', async ({ page }) => {
    await page.getByRole('link', { name: 'Add node' }).click()
    await page.getByLabel('Address of the new node').fill('192.0.2.5')
    await page.keyboard.press('Escape')
    await page.getByRole('alertdialog').getByRole('button', { name: 'Keep editing' }).click()
    await expect(page.getByLabel('Address of the new node')).toHaveValue('192.0.2.5')
  })
})

test('a node that does not wait to be joined says how to allow it', async ({ page }) => {
  await page.goto('/cluster/add-node?state=not_joinable')
  await page.getByLabel('Address of the new node').fill('192.0.2.5')
  await page.keyboard.press('Enter')
  await expect(page.getByText('minidns cluster joinable')).toBeVisible()
  await page.getByRole('button', { name: 'Change the address' }).click()
  await expect(page.getByLabel('Address of the new node')).toHaveValue('192.0.2.5')
  await page.getByRole('button', { name: 'Add node' }).click()
  await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible()
  await page.keyboard.press('Escape')
  const row = page.getByRole('row', { name: /^192\.0\.2\.5/ })
  await expect(row).toContainText('Was not added')
  await row.click()
  await page.getByRole('button', { name: 'Do not add it' }).click()
  await expect(row).toHaveCount(0)
})

test('a person who may not change the cluster sees a node without its actions', async ({ page }) => {
  await page.goto('/cluster/nodes/pi-2?as=viewer')
  const drawer = page.getByRole('dialog', { name: 'pi-2' })
  await expect(drawer).toContainText('Yes, it is next')
  await expect(drawer.getByRole('button')).toHaveCount(1)
  await page.goto('/cluster/add-node?as=viewer')
  await expect(page.getByText('Only root can add a node.')).toBeVisible()
})

test('a node that was removed says so', async ({ page }) => {
  await page.goto('/cluster/nodes/pi-9')
  await expect(page.getByRole('dialog', { name: 'This node is gone' })).toBeVisible()
})

test('a change that stopped DNS on one node is explained in its drawer, and reverted there', async ({ page }) => {
  await page.goto('/cluster/nodes/pi-2?state=quarantined')
  const drawer = page.getByRole('dialog', { name: 'pi-2' })
  await expect(drawer).toContainText('ada changed the memory limit for minidns from 256MB to 64MB.')
  await drawer.getByRole('button', { name: 'Revert this change on all nodes' }).click()
  await expect(drawer.getByText('Put back the memory limit for minidns to 256MB on all nodes.')).toBeVisible()
  await expect(drawer.getByText('A change stopped DNS here')).toHaveCount(0)
  await expect.poll(() => drawer.evaluate((element) => element.contains(document.activeElement))).toBe(true)
})

test('a change that stopped DNS on one node is reverted from its row', async ({ page }) => {
  await page.goto('/cluster?state=quarantined')
  await expect(page.getByText('If pi-1 fails, nas-1 takes over.')).toBeVisible()
  await page.getByRole('button', { name: 'More about pi-2' }).click()
  await page.getByRole('button', { name: 'Revert this change on all nodes' }).click()
  await expect(page.getByText('If pi-1 fails, pi-2 takes over.')).toBeVisible()
})

test('a single node can be joined by another cluster for a while', async ({ page }) => {
  await page.goto('/cluster?state=fresh')
  await expect(page.getByRole('columnheader', { name: 'Role' })).toHaveCount(0)
  await page.getByRole('link', { name: 'pi-2' }).click()
  const drawer = page.getByRole('dialog', { name: 'pi-2' })
  await drawer.getByRole('button', { name: 'Allow this node to be joined' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Allow for 10 minutes' }).click()
  await expect(drawer.getByText('Another cluster with the same key can add pi-2 until')).toBeVisible()
  await expect.poll(() => drawer.evaluate((element) => element.contains(document.activeElement))).toBe(true)
  await page.keyboard.press('Escape')
  await expect(page.getByText('Answering, can be joined')).toBeVisible()
  await page.getByRole('link', { name: 'pi-2' }).click()
  await drawer.getByRole('button', { name: 'Stop waiting' }).click()
  await expect(drawer.getByText('pi-2 can no longer be joined.')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByText('can be joined')).toHaveCount(0)
})

test('health shows what needs attention, for one node or for all', async ({ page }) => {
  await page.goto('/health/checks')
  await expect(page.getByRole('row', { name: /pi-2 cannot reach Resolver B/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /Devices get answers/ })).toBeVisible()
  await page.getByText('All checks').click()
  await page.getByRole('button', { name: 'Show all 17' }).click()
  await expect(page.getByRole('row', { name: /sys.clock/ })).toBeVisible()
  await page.getByLabel('Node', { exact: true }).click()
  await page.getByRole('option', { name: 'pi-1' }).click()
  await expect(page).toHaveURL(/node=pi-1/)
  const checks = page.getByRole('table', { name: 'Checks', exact: true })
  await expect(checks.getByRole('row', { name: /nas-1 cannot be reached/ })).toBeVisible()
  await expect(checks.getByRole('row', { name: /pi-2 cannot reach Resolver B/ })).toHaveCount(0)
  await page.getByRole('link', { name: 'Open nas-1' }).first().click()
  await expect(page.getByRole('dialog', { name: 'nas-1' })).toContainText('No answer for 4 minutes')
})

test.describe('in safe mode', () => {
  test.use({ start: '/health/checks?state=safe-mode' })

  test('root applies a change again and leaves', async ({ page }) => {
    await page.getByRole('button', { name: 'Apply again: Memory' }).click()
    await expect(page.getByRole('row', { name: /Memory for remembered answers/ })).toContainText('Applied again')
    await page.getByRole('button', { name: 'Leave safe mode' }).click()
    await expect(page.getByText('DNS is working.')).toBeVisible()
    await expect(page.getByText('2 changes were reverted')).toHaveCount(0)
  })

  test('a change is tried again with the value that failed', async ({ page }) => {
    await page.getByRole('button', { name: 'More about Memory for remembered answers' }).click()
    await page.getByRole('link', { name: 'Edit and try again: Memory' }).click()
    await expect(page.getByLabel('Value for all nodes', { exact: true })).toHaveValue('96MB')
    await expect(page.getByText('Not saved yet')).toBeVisible()
  })
})

test.describe('with conflicts', () => {
  test.use({ start: '/cluster/conflicts?state=conflicts' })

  test('one side is kept after the name of the other is typed', async ({ page }) => {
    await page.getByRole('radio', { name: 'pi-2’s side' }).check()
    await page.getByRole('button', { name: 'Keep pi-2’s side' }).click()
    const dialog = page.getByRole('alertdialog')
    await dialog.getByLabel('Type pi-1 to confirm').fill('pi-1')
    await dialog.getByRole('button', { name: 'Discard pi-1’s version' }).click()
    await expect(page.getByText('Nothing is left to choose.')).toBeVisible()
    await expect(page.getByText('Two nodes changed the same items')).toHaveCount(0)
  })

  test('each item can have its own side', async ({ page }) => {
    await page.getByRole('button', { name: 'Choose separately' }).click()
    const setting = page.getByRole('radiogroup', { name: 'Setting: answer for a blocked name' })
    await setting.getByRole('radio', { name: 'pi-2’s side' }).check()
    await expect(page.getByText('This combination works')).toBeVisible()
    await page.getByRole('button', { name: 'Keep pi-1’s name and pi-2’s setting' }).click()
    await expect(page.getByRole('alertdialog').getByRole('listitem')).toHaveText([
      'Local name nas.home.example.com: as on pi-1’s side',
      'Setting: answer for a blocked name: as on pi-2’s side',
    ])
  })
})

test('what two nodes changed is locked until a side is chosen', async ({ page }) => {
  const note = page.getByText('Two nodes changed this')
  await page.goto('/local-dns/home.example.com/names/nas.home.example.com?state=conflicts')
  await expect(page.getByRole('dialog', { name: 'nas.home.example.com' }).getByText('Two nodes changed this')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeDisabled()
  await expect(page.getByRole('button', { name: 'Delete name' })).toBeDisabled()
  await page.goto('/settings?edit=dns.block.response&state=conflicts')
  await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeDisabled()
  await page.getByRole('dialog').getByRole('link', { name: 'Open conflicts' }).click()
  await page.getByRole('button', { name: 'Keep pi-1’s side' }).click()
  await page.getByLabel('Type pi-2 to confirm').fill('pi-2')
  await page.getByRole('button', { name: 'Discard pi-2’s version' }).click()
  await expect(page.getByText('Both conflicts are settled.')).toBeVisible()
  await page.getByRole('link', { name: 'Settings', exact: true }).click()
  await expect(page.getByRole('row', { name: /^Answer for a blocked name/ })).toBeVisible()
  await expect(note).toHaveCount(0)
})

test('a person who may not choose sees the sides without buttons', async ({ page }) => {
  await page.goto('/cluster/conflicts?state=conflicts&as=editor')
  await expect(page.getByText('Only root can choose which side is kept.')).toBeVisible()
  await expect(page.getByText('Ask an administrator')).toBeVisible()
  await expect(page.getByRole('radio')).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Keep pi-1’s side' })).toHaveCount(0)
})

test.describe('banners', () => {
  test('one is shown, and the other is one click away', async ({ page }) => {
    await page.goto('/query-log?state=two-banners')
    await expect(page.getByText('Two nodes changed the same items')).toHaveCount(0)
    await page.getByRole('button', { name: 'and 1 more', exact: true }).click()
    await page.getByRole('link', { name: 'Resolve' }).click()
    await expect(page.getByRole('heading', { name: 'pi-1 and pi-2 both changed' })).toBeVisible()
    await expect(page.getByRole('link', { name: 'Resolve' })).toHaveCount(0)
  })

  test('a lost node offers the others', async ({ page }) => {
    await page.goto('/?state=lost')
    await expect(page.getByText('Lost contact with pi-2. Retrying.')).toBeVisible({ timeout: 8_000 })
    await expect(page.getByRole('link', { name: '192.0.2.1' })).toBeVisible()
  })
})

test.describe('on a phone', () => {
  test.use({ viewport: phone })

  for (const path of ['/cluster', '/cluster/nodes/pi-2?state=quarantined', '/health/checks?state=safe-mode', '/cluster/conflicts?state=conflicts']) {
    test(`nothing is wider than the screen on ${path}`, async ({ page }) => {
      await page.goto(path)
      await expect(page.getByRole('table')).not.toHaveCount(0)
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(phone.width)
    })
  }

  test('a tap on a node opens its drawer, with what the row leaves out', async ({ page }) => {
    await page.goto('/cluster')
    await page.getByRole('row', { name: /^pi-2/ }).click()
    const drawer = page.getByRole('dialog', { name: 'pi-2' })
    await expect(drawer).toContainText('0.3.0')
    await expect(drawer.getByRole('button', { name: 'Remove from the cluster' })).toBeInViewport()
  })

  test('the buttons of a reverted change are there', async ({ page }) => {
    await page.goto('/health/checks?state=safe-mode')
    await expect(page.getByRole('button', { name: 'Apply again: Memory' })).toBeVisible()
  })
})
