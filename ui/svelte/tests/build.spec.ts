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
