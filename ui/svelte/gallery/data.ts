import type { KnownClients } from '../src/dns/clients'
import type { ExplainedQuery } from '../src/dns/queries'

// Example data, with the names and addresses that are reserved for documentation.

export const longName = 'a-very-long-name-that-does-not-fit-on-one-line-of-a-phone.video.home.example.com'

export const known: KnownClients = {
  groups: [
    { id: 'guests', name: 'Guests', prefixes: ['192.0.2.128/26'], deviceCount: 5 },
    { id: 'kids', name: 'Kids', prefixes: ['192.0.2.31', '192.0.2.32', '192.0.2.33'], deviceCount: 3 },
    { id: 'tvs', name: 'TVs', prefixes: ['192.0.2.70', '192.0.2.71'], deviceCount: 2 },
  ],
  devices: [
    { name: 'Living room TV', address: '192.0.2.70', lastSeen: '2 minutes ago' },
    { name: 'Kitchen tablet', address: '192.0.2.31', lastSeen: '4 minutes ago' },
    { name: 'Phone', address: '192.0.2.40', lastSeen: '1 hour ago' },
    { address: '192.0.2.21', lastSeen: 'yesterday' },
  ],
}

export interface Query {
  id: string
  time: string
  client: string
  name: string
  result: string
  mark?: 'blocked' | 'bad'
  took: string
}

export const queries: Query[] = [
  {
    id: '1',
    time: '13:58:07',
    client: 'Living room TV',
    name: 'ads.example.com',
    result: 'Blocked by Ads',
    mark: 'blocked',
    took: '0 ms',
  },
  {
    id: '2',
    time: '13:58:07',
    client: 'Kitchen tablet',
    name: 'www.example.com',
    result: 'Answered from cache',
    took: '0 ms',
  },
  {
    id: '3',
    time: '13:57:58',
    client: 'Office laptop',
    name: 'slow.example.org',
    result: 'No answer from upstream',
    mark: 'bad',
    took: '2,000 ms',
  },
  {
    id: '4',
    time: '13:57:52',
    client: 'Kitchen tablet',
    name: longName,
    result: 'Answered by Resolver A',
    took: '14 ms',
  },
]

export interface AllowedName {
  name: string
  covers: string
  group: string
  added: string
  asked: string
}

export const allowedNames: AllowedName[] = [
  { name: 'cdn.example.net', covers: 'Only this name', group: 'Everyone', added: '3 days ago by ada', asked: '412' },
  { name: longName, covers: 'And every name below it', group: 'TVs', added: '3 weeks ago by ada', asked: '1,906' },
  { name: 'pay.example.com', covers: 'Only this name', group: 'Kids', added: '5 months ago by ada', asked: '4' },
]

export interface Node {
  name: string
  role: string
  mark: 'ok' | 'bad'
  health: string
  successor: string
  version: string
}

export const nodes: Node[] = [
  { name: 'pi-1', role: 'Primary', mark: 'ok', health: 'Answering', successor: 'It is the primary', version: '0.3.0' },
  { name: 'pi-2', role: 'Standby', mark: 'ok', health: 'Answering', successor: 'Yes, it is next', version: '0.3.0' },
  {
    name: 'nas-1',
    role: 'Standby',
    mark: 'bad',
    health: 'No answer for 4 minutes',
    successor: 'No. It cannot be reached',
    version: '0.2.9',
  },
]

export interface Resolver {
  name: string
  address: string
  state: string
  time: string
  caveat?: string
}

export interface ResolverGroup {
  title: string
  note: string
  rows: Resolver[]
}

export const resolverGroups: ResolverGroup[] = [
  {
    title: 'Default',
    note: 'Every name that no rule sends elsewhere.',
    rows: [
      { name: 'Resolver A', address: 'dns.example.net', state: 'Answering', time: '14 ms' },
      {
        name: 'Resolver B',
        address: '2001:db8::53',
        state: 'Answering',
        time: '21 ms',
        caveat: 'pi-2 cannot reach Resolver B, and asks Resolver A alone.',
      },
    ],
  },
  {
    title: 'Office VPN',
    note: 'Names in corp.example.com, by 1 rule.',
    rows: [{ name: 'Office resolver', address: '192.0.2.153', state: 'Answering', time: '32 ms' }],
  },
]

const kids = { id: 'kids', name: 'Kids' }
const tvs = { id: 'tvs', name: 'TVs' }
const tv = { address: '192.0.2.70', name: 'Living room TV', groups: [kids, tvs] }

export const blockedQuery: ExplainedQuery = {
  name: 'ads.example.com',
  client: tv,
  decidedBy: 'blocklist',
  lists: [{ id: 'ads', name: 'Ads', entry: 'ads.example.com', coversSubdomains: true }],
}

export const allowedQuery: ExplainedQuery = {
  ...blockedQuery,
  decidedBy: 'decision by hand',
  byHand: { decision: 'allow', clients: 'everyone', decidedBy: 'ada just now' },
  lists: [],
  upstream: {
    group: 'Default',
    resolvers: ['Resolver A', 'Resolver B'],
    answer: { resolver: 'Resolver A', tookMs: 19, values: ['198.51.100.7'] },
  },
}

export const localQuery: ExplainedQuery = {
  name: 'nas.home.example.com',
  client: { address: '192.0.2.140', groups: [{ id: 'guests', name: 'Guests' }] },
  decidedBy: 'local name',
  localName: {
    zone: 'home.example.com',
    answers: [
      { clients: 'VPN', values: ['192.0.2.200'] },
      { clients: 'TVs', values: ['192.0.2.11'] },
      { clients: 'Guests', values: [] },
      { clients: 'Everyone else', values: ['192.0.2.10'] },
    ],
    used: 2,
  },
  lists: [],
}
