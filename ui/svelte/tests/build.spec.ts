import { expect, test } from '@playwright/test'
import { build } from 'vite'

test('the gallery is not in the build', async () => {
  const result = await build({ logLevel: 'silent', build: { write: false } })
  const files = [result].flat().flatMap((part) => ('output' in part ? part.output : []))
  expect(files.map((file) => file.fileName)).toContain('index.html')
  for (const file of files) {
    expect(file.fileName).not.toContain('gallery')
    if (file.type === 'chunk') expect(file.moduleIds.filter((id) => id.includes('/gallery/'))).toEqual([])
  }
})

test('the API reference is loaded by itself, and the description comes only from the server', async () => {
  const result = await build({ logLevel: 'silent', build: { write: false } })
  const files = [result].flat().flatMap((part) => ('output' in part ? part.output : []))
  const chunks = files.filter((file) => file.type === 'chunk')
  const own = chunks.find((chunk) => chunk.fileName.includes('ApiReference'))
  expect(own?.isDynamicEntry).toBe(true)
  for (const chunk of chunks) {
    const parts = chunk.moduleIds.filter((id) => id.includes('/pages/api/') && !id.includes('ApiReferencePage'))
    if (chunk !== own) expect(parts).toEqual([])
  }
  for (const file of files) expect(file.type === 'chunk' ? file.code : String(file.source)).not.toContain('getDescription')
})
