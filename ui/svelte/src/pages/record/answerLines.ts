import type { Answer } from '../../api/zones'

export interface AnswerLine {
  words?: string
  values: string[]
  type?: string
}

// getAnswerLines says what an answer gives. The addresses share a line, and each other record has its own.
export function getAnswerLines({ action, records = {} }: Answer): AnswerLine[] {
  if (action === 'nxdomain') return [{ words: 'Name does not exist', values: [] }]
  if (action === 'nodata') return [{ words: 'Empty answer', values: [] }]
  if (action === 'forward') return [{ words: 'The public answer', values: [] }]
  if (records.CNAME) return [{ words: 'Alias of', values: records.CNAME.slice(0, 1) }]
  const addresses = [...(records.A ?? []), ...(records.AAAA ?? [])]
  const lines: AnswerLine[] = [
    ...(addresses.length > 0 ? [{ values: addresses }] : []),
    ...(records.MX ?? []).map((value) => {
      const [priority, server] = value.split(' ')
      return { words: 'Mail goes to', values: [server], type: `MX ${priority}` }
    }),
    ...(records.SRV ?? []).map((value) => {
      const [, , port, server] = value.split(' ')
      return { words: 'Service at', values: [`${server}:${port}`], type: 'SRV' }
    }),
    ...(records.TXT ?? []).map((value) => ({ words: 'Text', values: [`"${value}"`], type: 'TXT' })),
  ]
  return lines.length > 0 ? lines : [{ words: 'No address yet', values: [] }]
}
