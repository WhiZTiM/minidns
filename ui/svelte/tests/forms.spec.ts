import type { Page } from '@playwright/test'
import { expect, test } from './fixtures'

const getForm = (page: Page) => page.getByRole('region', { name: 'Form', exact: true })

test('a form is sent with keys, and goes to the first field with an error', async ({ page }) => {
  const form = getForm(page)
  await form.getByRole('button', { name: 'Add list' }).focus()
  await page.keyboard.press('Enter')
  await expect(form.getByText('Sent 1 times.')).toBeVisible()
  await expect(form.getByLabel('List name')).toBeFocused()

  await page.keyboard.type('Ads')
  await page.keyboard.press('ControlOrMeta+Enter')
  await expect(form.getByRole('status')).toHaveText('Saved')
})

test('a disabled form is not sent, and says why', async ({ page }) => {
  const form = getForm(page)
  await form.getByLabel('Saving is not possible').check()
  await form.getByLabel('List name').focus()
  await page.keyboard.press('Enter')
  await page.keyboard.press('ControlOrMeta+Enter')
  const submit = form.getByRole('button', { name: 'Add list' })
  await submit.click({ force: true })
  await expect(submit).toHaveAccessibleDescription('The cluster is choosing a primary.')
  await expect(form.getByText('Sent 0 times.')).toBeVisible()
})

test('a button keeps the focus when it is no longer disabled', async ({ page }) => {
  const specimen = page.getByRole('region', { name: 'Button', exact: true })
  const save = specimen.getByRole('button', { name: 'Save' })
  await save.focus()
  await specimen.getByLabel('The cluster has a primary').evaluate((checkbox: HTMLInputElement) => checkbox.click())
  await expect(save).not.toHaveAttribute('aria-disabled')
  await expect(save).toBeFocused()
})

test('a disabled Combobox cannot be changed', async ({ page }) => {
  const field = page.getByRole('combobox', { name: 'Not for you' })
  await expect(field).toBeDisabled()
  await expect(page.locator('.frame', { has: field }).getByRole('button', { name: 'Remove Kids' })).toBeDisabled()
})
