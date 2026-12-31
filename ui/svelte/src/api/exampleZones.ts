// The example data of zones.ts, and what the server would work out from a draft. It goes when the server is asked.

import { exampleState } from './api'
import { isWithin, known } from './clients'
import type { Answer, ClientOutcome, DraftCheck, DraftWarning, LocalName, NameBody, Zone } from './zones'

interface Group {
  id: string
  name: string
  prefixes: string[]
}

export const exampleZones: Zone[] = [
  { name: 'home.example.com', unlisted: 'not_found', ttl: 300 },
  { name: 'example.com', unlisted: 'forward', ttl: 300 },
]

const saved = { version: 'v12', changedBy: 'ada', changedAt: Date.now() - 3 * 86_400_000 }

export const exampleNames: LocalName[] = [
  {
    ...saved,
    name: 'nas.home.example.com',
    answers: [
      {
        clients: ['vpn'],
        records: { A: ['192.0.2.200'], ...(exampleState === 'records' ? { TXT: ['site=vpn'] } : {}) },
      },
      { clients: ['tvs'], records: { A: ['192.0.2.11'] } },
      { clients: ['guests'], action: 'nxdomain' },
      ...(exampleState === 'warning' ? [{ clients: ['192.0.2.70'], records: { A: ['192.0.2.12'] } }] : []),
      {
        records: {
          A: ['192.0.2.10'],
          AAAA: ['2001:db8::10'],
          ...(exampleState === 'records' ? { TXT: ['site=home'] } : {}),
        },
      },
    ],
  },
  { ...saved, name: 'printer.home.example.com', answers: [{ records: { A: ['192.0.2.30'] } }] },
  { ...saved, name: 'www.home.example.com', answers: [{ records: { CNAME: ['nas.home.example.com'] } }] },
  {
    ...saved,
    name: 'home.example.com',
    answers: [{ records: { MX: ['10 mail.example.org'], TXT: ['v=spf1 -all'] } }],
  },
  {
    ...saved,
    name: 'www.example.com',
    answers: [{ clients: ['guests'], action: 'forward' }, { records: { A: ['192.0.2.10'] } }],
  },
]

// Only these exist on the internet of the example.
const publicNames = ['mail.example.com', 'mail.example.org', 'mail.example.net']

export function findPublicName(zone: string) {
  return publicNames.find((name) => name.endsWith(`.${zone}`))
}

// Seen lately, so that the clients of the examples are ones that exist.
const seen = ['192.0.2.201', '192.0.2.70', '192.0.2.71', '192.0.2.140', '192.0.2.21', '192.0.2.31', '192.0.2.40']

export function checkExampleDraft({ answers, newClientGroups }: NameBody, client: string): DraftCheck {
  const newGroups = Object.entries(newClientGroups ?? {}).map(([id, group]) => ({ id, ...group }))
  const groups: Group[] = [...known.groups, ...newGroups]
  const prefixes = answers.map((answer) => getPrefixes(answer, groups))
  const candidates = [...seen, ...prefixes.flatMap((list) => list?.map((prefix) => prefix.split('/')[0]) ?? [])]
  const outcomes = candidates.map((address) => decide(address, answers, groups))

  return {
    client: decide(client, answers, groups),
    examples: answers.flatMap((_, index) => outcomes.find(({ answer }) => answer === index) ?? []),
    warnings: [
      ...findNeverUsed(prefixes),
      // The tablet of the Kids has been seen on IPv6.
      ...answers.flatMap(({ clients }, answer): DraftWarning[] =>
        clients?.includes('kids') ? [{ kind: 'ipv4_only', answer, group: 'Kids' }] : [],
      ),
      ...(exampleState === 'router' ? [{ kind: 'one_source' as const, address: '192.0.2.1' }] : []),
    ],
  }
}

export function decide(address: string, answers: Answer[], groups: Group[] = known.groups): ClientOutcome {
  const isIn = (prefixes: string[]) => prefixes.some((prefix) => isWithin(address, prefix))
  return {
    address,
    groups: groups.filter((group) => isIn(group.prefixes)).map(({ name }) => name),
    answer: answers.findIndex((answer) => isIn(getPrefixes(answer, groups) ?? [address])),
  }
}

// Undefined for everyone.
function getPrefixes({ clients }: Answer, groups: Group[]) {
  return clients?.flatMap((key) => groups.find((group) => group.id === key)?.prefixes ?? [key])
}

function findNeverUsed(prefixes: (string[] | undefined)[]): DraftWarning[] {
  return prefixes.flatMap((list, answer) => {
    if (!list?.length) return []
    const coveredBy = list.map((prefix) =>
      prefixes.slice(0, answer).findIndex((earlier) => earlier?.some((other) => isWithin(prefix, other))),
    )
    if (coveredBy.includes(-1)) return []
    return [{ kind: 'never_used', answer, coveredBy: Math.min(...coveredBy), address: list[0] }]
  })
}
