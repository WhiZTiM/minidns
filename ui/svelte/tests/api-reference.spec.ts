import { test as base, type Page, type Request } from '@playwright/test'
import { readFileSync } from 'node:fs'
import { expect, phone, test } from './fixtures'

const descriptionPath = '**/api/v1/openapi.json'
const example = readFileSync(new URL('./api-description.json', import.meta.url), 'utf8')

// Answers with a description in place of that of the server.
async function describeWith(page: Page, body: string) {
  await page.route(descriptionPath, (route) => route.fulfill({ contentType: 'application/json', body }))
}

// Collects what the page sends to the API, and answers it.
async function answerRequests(page: Page, status = 200, body = '{"data":[]}') {
  const requests: Request[] = []
  await page.route('**/api/v1/dns/**', (route) => {
    requests.push(route.request())
    return route.fulfill({ status, contentType: 'application/json', body })
  })
  return requests
}

test.describe('the description of the server', () => {
  test.use({ start: '/' })

  test('is reached from the account menu', async ({ page }) => {
    await page.getByRole('banner').getByRole('button', { name: /root/ }).click()
    await page.getByRole('menuitem', { name: 'API reference' }).click()
    await expect(page).toHaveURL('/api-reference')
    await page.getByRole('link', { name: /openapi\.json/ }).click()
    const drawer = page.getByRole('dialog', { name: 'Read this description' })
    await drawer.getByText(/^Try it/).click()
    await drawer.getByRole('button', { name: 'Send request' }).click()
    await expect(drawer.getByText(/^200 OK, after \d+ ms$/)).toBeVisible()
    await expect(drawer.getByText('"openapi": "3.1.0"')).toBeVisible()
  })

  test('is reached from the menu of a phone', async ({ page }) => {
    await page.setViewportSize(phone)
    await page.getByRole('button', { name: /menu/i }).click()
    await page.getByRole('link', { name: 'API reference' }).click()
    await expect(page.getByRole('heading', { name: 'API reference' })).toBeVisible()
    await expect(page.getByRole('link', { name: /openapi\.json/ })).toBeVisible()
  })
})

test.describe('the example', () => {
  test.beforeEach(async ({ page }) => {
    await describeWith(page, example)
    await page.goto('/api-reference')
  })

  test('operations are found by their words', async ({ page }) => {
    await expect(page.getByRole('link', { name: /\/dns\/|\/config/ })).toHaveCount(9)
    const search = page.getByRole('searchbox', { name: 'Find an operation' })
    await search.fill('put record')
    await expect(page.getByRole('link', { name: /\/dns\/|\/config/ })).toHaveCount(1)
    await search.fill('nothing like it')
    await page.getByRole('button', { name: 'Show all' }).click()
    await expect(page.getByRole('link', { name: /\/dns\/|\/config/ })).toHaveCount(9)
  })

  test('all lines of the table have the same height', async ({ page }) => {
    const links = page.getByRole('row').filter({ has: page.getByRole('link') })
    await expect(links).toHaveCount(9)
    const heights = await links.evaluateAll((rows) => rows.map((row) => row.getBoundingClientRect().height))
    // The frame is the line under the last one.
    expect(Math.max(...heights) - Math.min(...heights)).toBeLessThanOrEqual(1)
  })

  test('an operation has an address, and shows its schemas', async ({ page }) => {
    await page.goto('/api-reference/putRecord')
    const drawer = page.getByRole('dialog', { name: 'Create or replace a record' })
    await expect(drawer).toContainText('a bearer token, or the cookie minidns_session with the header X-CSRF-Token')
    await expect(drawer).toContainText('0 to 604800')
    await drawer.getByText('Each entry', { exact: true }).first().click()
    for (const action of ['values', 'alias', 'block', 'forward']) {
      await expect(drawer.getByText(`action: ${action}`)).toBeVisible()
    }
    await expect(drawer.locator('strong code', { hasText: 'action' }).first()).toBeVisible()
    await drawer.getByText('action: block').click()
    await expect(drawer.getByText('One of nxdomain, zero_address')).toBeVisible()
    await drawer.getByText(/^429/).click()
    await expect(drawer.getByText('Retry-After').first()).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL('/api-reference')
  })

  test('a schema that has itself inside opens step by step', async ({ page }) => {
    await page.goto('/api-reference/lookup')
    const drawer = page.getByRole('dialog')
    await drawer.getByText(/^200/).click()
    await drawer.getByLabel('Each entry of data').click()
    await drawer.getByLabel('Each entry of steps').click()
    const children = drawer.getByLabel('Each entry of children')
    await children.click()
    await expect(children).toHaveCount(2)
  })

  test('a planned operation cannot be tried', async ({ page }) => {
    await page.goto('/api-reference/putSetting')
    const drawer = page.getByRole('dialog', { name: 'Change a setting' })
    await expect(drawer.getByText('The server does not have this yet.')).toBeVisible()
    await expect(drawer.getByText(/^Try it/)).toHaveCount(0)
  })

  test('an operation that does not exist says so', async ({ page }) => {
    await page.goto('/api-reference/nothing')
    await expect(page.getByRole('dialog', { name: 'There is no such operation' })).toBeVisible()
  })

  test('a request is encoded, and only what was typed is sent', async ({ page }) => {
    const requests = await answerRequests(page)
    await page.goto('/api-reference/getRecord')
    const drawer = page.getByRole('dialog')
    await drawer.getByText(/^Try it/).click()
    await drawer.getByRole('textbox', { name: 'name' }).fill('a/b?c#d %2e')
    await drawer.getByRole('button', { name: 'Send request' }).click()
    await expect(drawer.getByText(/^200, after|^200 OK, after/)).toBeVisible()
    expect(new URL(requests[0].url()).pathname).toBe('/api/v1/dns/records/a%2Fb%3Fc%23d%20%252e/A')
    expect(requests[0].headers()).not.toHaveProperty('x-host')
  })

  test('what cannot be sent is said at its field', async ({ page }) => {
    const requests = await answerRequests(page)
    await page.goto('/api-reference/putRecord')
    const drawer = page.getByRole('dialog')
    await drawer.getByText(/^Try it/).click()
    const name = drawer.getByRole('textbox', { name: 'name', exact: true })
    const send = drawer.getByRole('button', { name: 'Send request' })
    for (const steps of ['.', '..']) {
      await name.fill(steps)
      await send.click()
      await expect(drawer.getByText('This cannot be a part of an address.')).toBeVisible()
      await expect(name).toBeFocused()
    }
    await name.fill('')
    await drawer.getByRole('textbox', { name: 'X-Host' }).fill('nöde ✓')
    await drawer.getByRole('textbox', { name: 'Body' }).fill('{"ttl":')
    await send.click()
    await expect(drawer.getByText('This is needed.')).toBeVisible()
    await expect(drawer.getByText('A header cannot have these characters.')).toBeVisible()
    await expect(drawer.getByText('This is not JSON.')).toBeVisible()
    expect(requests).toEqual([])
  })

  test('a write has a key, a new one after it was done, and no CSRF token', async ({ page }) => {
    const requests = await answerRequests(page)
    await page.goto('/api-reference/putRecord')
    const drawer = page.getByRole('dialog')
    await drawer.getByText(/^Try it/).click()
    for (const count of [1, 2]) {
      await drawer.getByRole('button', { name: 'Send request' }).click()
      await expect.poll(() => requests.length).toBe(count)
      await expect(drawer.getByRole('button', { name: 'Send request' })).toBeEnabled()
    }
    const keys = requests.map((request) => request.headers()['idempotency-key'])
    expect(keys[0]).toMatch(/^[0-9a-f]{32}$/)
    expect(keys[1]).not.toBe(keys[0])
    expect(requests[0].headers()).not.toHaveProperty('x-csrf-token')
    expect(requests[0].postDataJSON()).toMatchObject({ ttl: 300 })
  })

  test('DELETE asks first', async ({ page }) => {
    const requests = await answerRequests(page)
    await page.goto('/api-reference/deleteRecord')
    const drawer = page.getByRole('dialog')
    await drawer.getByText(/^Try it/).click()
    await drawer.getByRole('button', { name: 'Send request' }).click()
    const question = page.getByRole('alertdialog')
    await question.getByRole('button', { name: 'Cancel' }).click()
    expect(requests).toEqual([])
    await drawer.getByRole('button', { name: 'Send request' }).click()
    await question.getByRole('button', { name: 'Send request' }).click()
    await expect.poll(() => requests.map((request) => request.method())).toEqual(['DELETE'])
  })

  test('only the start of a very long answer is shown', async ({ page }) => {
    await answerRequests(page, 200, 'x'.repeat(1_000_000))
    await page.goto('/api-reference/getRecord')
    const drawer = page.getByRole('dialog')
    await drawer.getByText(/^Try it/).click()
    await drawer.getByRole('button', { name: 'Send request' }).click()
    await expect(drawer.getByText('Start of the answer. It is too long to show.')).toBeVisible()
    expect((await drawer.innerText()).length).toBeLessThan(250_000)
  })
})

test('text of the description is never HTML', async ({ page }) => {
  const text = '<img src=x onerror=alert(1)> **bold** and `code`, 2 ** 3 and a lone ` here'
  const schema = { type: 'object', properties: { '<b>': { type: 'string', description: text } } }
  const answer = { description: text, content: { 'application/json': { schema } } }
  const get = { operationId: 'x', tags: ['<i>'], summary: '<u>All</u>', description: text, responses: { 200: answer } }
  const info = { title: '', version: '1' }
  await describeWith(page, JSON.stringify({ openapi: '3.1.0', info, paths: { '/x': { get } } }))
  await page.goto('/api-reference/x')
  const drawer = page.getByRole('dialog', { name: '<u>All</u>' })
  await expect(drawer.getByText(/2 \*\* 3 and a lone ` here/).first()).toBeVisible()
  await expect(drawer.locator('strong', { hasText: 'bold' }).first()).toBeVisible()
  await expect(drawer.locator('img, u, b, i')).toHaveCount(0)
})

test('an operation of another server cannot be tried', async ({ page }) => {
  for (const url of ['https://example.com/api', '//example.com', '@example.com', '/\\example.com']) {
    await describeWith(page, JSON.stringify({ ...JSON.parse(example), servers: [{ url }] }))
    await page.goto('/api-reference/listRecords')
    const drawer = page.getByRole('dialog', { name: 'List records' })
    await expect(drawer.getByRole('heading', { name: 'Parameters' })).toBeVisible()
    const isOffered = (await drawer.getByText(/^Try it/).count()) > 0
    // "@example.com" is only a strange path on this server.
    expect(isOffered, url).toBe(url === '@example.com')
  }
})

test('a wrong operation does not break the others', async ({ page }) => {
  const wrong = { operationId: 'x', summary: 'Wrong', requestBody: { $ref: '#/nowhere' } }
  const description = { ...JSON.parse(example), paths: { '/x': { get: wrong }, '/y': { get: { summary: 'Right' } } } }
  await describeWith(page, JSON.stringify(description))
  await page.goto('/api-reference/x')
  await expect(page.getByText('The description of this operation is wrong.')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByText('The description says more than this page can show.')).toBeVisible()
  await expect(page.getByRole('link', { name: '/y' })).toBeVisible()
})

test('what is no description is said, and loaded again', async ({ page }) => {
  await describeWith(page, '{"openapi":"2.0"}')
  await page.goto('/api-reference')
  await expect(page.getByText('What the server sent is not an OpenAPI 3.1 description.')).toBeVisible()
  await page.unroute(descriptionPath)
  await page.getByRole('button', { name: 'Retry' }).click()
  await expect(page.getByRole('link', { name: /openapi\.json/ })).toBeVisible()
})

test('damaged parts of a description do not break the shell', async ({ page }) => {
  await describeWith(page, '{"openapi":"3.1.0","info":{},"tags":5,"paths":{"/x":{"get":{}}}}')
  await page.goto('/api-reference')
  await expect(page.getByText('The description of the API is damaged.')).toBeVisible()
  await expect(page.getByRole('banner')).toBeVisible()
})

// The browser writes each of these failures to the console, so they do not use the fixture.
base('a page that cannot be loaded says so', async ({ page }) => {
  await page.route('**/assets/ApiReference-*.js', (route) => route.abort())
  await page.goto('/api-reference')
  await expect(page.getByText('This page could not be loaded.')).toBeVisible()
})

base('a server that does not answer is said', async ({ page }) => {
  await page.route(descriptionPath, (route) => route.abort())
  await page.goto('/api-reference')
  await expect(page.getByText('The server does not answer.')).toBeVisible()
  await page.route(descriptionPath, (route) => route.fulfill({ status: 503 }))
  await page.getByRole('button', { name: 'Retry' }).click()
  await expect(page.getByText('The server answered with status 503.')).toBeVisible()
})
