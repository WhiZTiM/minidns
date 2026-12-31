import type { Client } from '../dns/clients'
import { answerRead, ApiError, confirmWrite, exampleState } from './api'
import { addExampleGroups, type describeClient } from './clients'

export interface BlocklistSettings {
  name: string
  address: string
  // "allow" is a list of names that are answered even when another list has them.
  kind: 'block' | 'allow'
  appliesTo: 'everyone' | 'except' | 'only'
  // Whom it is not or only for.
  clients: Client[]
  isUpdatedDaily: boolean
  isOn: boolean
}

export interface Blocklist extends BlocklistSettings {
  id: string
  // Of the version in use. Left out until the first one is there.
  updatedAt?: number
  names: number
  // That are on another list too.
  sharedNames: number
  // Queries in the last 24 hours.
  blocked: number
  fetching?: { step: 1 | 2 | 3; megabytes: number; lines: number }
  // Why the last update failed.
  problem?: { kind: 'not found' } | { kind: 'shrunk'; names: number } | { kind: 'web page' }
}

export interface Blocklists {
  lists: Blocklist[]
  // A name on two lists is counted once.
  uniqueNames: number
  memoryMB: number
}

const hour = 60 * 60_000
const trackersAddress = 'https://lists.example.org/trackers.txt'
const common = {
  kind: 'block' as const,
  appliesTo: 'everyone' as const,
  clients: [],
  isOn: true,
  isUpdatedDaily: true,
  updatedAt: Date.now() - 3 * hour,
}

let lists: Blocklist[] = [
  {
    ...common,
    id: 'ads',
    name: 'Ads',
    address: 'https://lists.example.com/ads.txt',
    names: 182_040,
    sharedNames: 21_460,
    blocked: 5480,
  },
  {
    ...common,
    id: 'trackers',
    name: 'Trackers',
    address: trackersAddress,
    updatedAt: Date.now() - (exampleState === 'fine' ? 3 : 9 * 24) * hour,
    problem: getTrackersProblem(),
    names: 61_900,
    sharedNames: 9130,
    blocked: 3190,
  },
  {
    ...common,
    id: 'tv',
    name: 'TV telemetry',
    address: 'https://lists.example.org/tv.txt',
    appliesTo: 'only',
    clients: [{ kind: 'group', id: 'tvs', name: 'TVs' }],
    names: 4120,
    sharedNames: 38,
    blocked: 388,
  },
  {
    ...common,
    id: 'malware',
    name: 'Malware',
    address: 'https://lists.example.net/malware.txt',
    updatedAt: Date.now() - 26 * hour,
    names: 28_300,
    sharedNames: 3110,
    blocked: 56,
  },
  {
    ...common,
    id: 'social',
    name: 'Social media',
    address: 'https://lists.example.net/social.txt',
    appliesTo: 'only',
    clients: [{ kind: 'group', id: 'kids', name: 'Kids' }],
    updatedAt: Date.now() - 26 * hour,
    isOn: false,
    names: 1960,
    sharedNames: 12,
    blocked: 0,
  },
]
if (exampleState === 'empty' || exampleState === 'fresh') lists = []

// When the lists that are being fetched were started.
const starts = new Map<string, number>()

function getTrackersProblem(): Blocklist['problem'] {
  if (exampleState === 'fine') return undefined
  return exampleState === 'shrunk' ? { kind: 'shrunk', names: 312 } : { kind: 'not found' }
}

export async function getBlocklists(): Promise<Blocklists> {
  lists = lists.map(continueFetching)
  const names = lists.reduce((sum, list) => sum + (list.isOn && !list.fetching ? list.names : 0), 0)
  const shared = lists.reduce((sum, list) => sum + (list.isOn && !list.fetching ? list.sharedNames : 0), 0)
  // Some are on more than two lists.
  return answerRead({ lists, uniqueNames: names - Math.round(shared * 0.84356), memoryMB: Math.ceil(names / 50_000) })
}

// getBrokenLists returns the lists in use whose last update failed. The status in the top bar names them.
export async function getBrokenLists(): Promise<Blocklist[]> {
  const { lists } = await getBlocklists()
  return lists.filter((list) => list.isOn && list.problem && !list.fetching)
}

export async function addBlocklist(typed: BlocklistSettings): Promise<Blocklist> {
  await confirmWrite()
  check(typed)
  const settings = makeGroups(typed)
  const id = crypto.randomUUID()
  starts.set(id, Date.now())
  const list: Blocklist = { ...settings, id, names: 0, sharedNames: 0, blocked: 0 }
  lists = [...lists, continueFetching(list)]
  return lists[lists.length - 1]
}

// A new address is fetched at once.
export async function updateBlocklist(id: string, typed: BlocklistSettings) {
  await confirmWrite()
  check(typed, id)
  const settings = makeGroups(typed)
  const isMoved = lists.find((list) => list.id === id)?.address !== settings.address
  if (isMoved) starts.set(id, Date.now())
  const problem = isMoved ? { problem: undefined } : {}
  lists = lists.map((list) => (list.id === id ? continueFetching({ ...list, ...settings, ...problem }) : list))
}

export async function deleteBlocklist(id: string) {
  await confirmWrite()
  lists = lists.filter((list) => list.id !== id)
}

// refreshBlocklist fetches it now. With acceptShrink it uses the version that was refused for being too small.
export async function refreshBlocklist(id: string, acceptShrink = false) {
  await confirmWrite()
  if (!acceptShrink) starts.set(id, Date.now())
  lists = lists.map((list) => {
    if (list.id !== id) return list
    if (acceptShrink && list.problem?.kind === 'shrunk') {
      return { ...list, names: list.problem.names, sharedNames: 0, problem: undefined, updatedAt: Date.now() }
    }
    return continueFetching(list)
  })
}

// The new groups are made together with the list.
function makeGroups(settings: BlocklistSettings): BlocklistSettings {
  const clients = settings.clients.map((client): Client => {
    if (client.kind !== 'new group') return client
    const id = client.name.toLowerCase().replaceAll(' ', '-')
    addExampleGroups({ [id]: client })
    return { kind: 'group', id, name: client.name }
  })
  return { ...settings, clients }
}

function check(settings: BlocklistSettings, id?: string) {
  const fields: Record<string, string> = {}
  if (!settings.name) fields.name = 'Give the list a name.'
  if (lists.some((list) => list.id !== id && list.name.toLowerCase() === settings.name.toLowerCase())) {
    fields.name = `There is a list ${settings.name} already.`
  }
  if (!/^https?:\/\/[^\s/]+/.test(settings.address)) fields.address = 'Type a web address that starts with https://.'
  if (settings.appliesTo !== 'everyone' && settings.clients.length === 0) fields.clients = 'Add at least one client.'
  if (Object.keys(fields).length === 0) return
  throw new ApiError('validation_failed', 'Not saved. Correct the marked fields.', fields)
}

// The address is checked for 1 second, downloaded for 4 and used after 1 more. The old address of Trackers is not
// found, and one that does not end in .txt turns out to be a web page.
function continueFetching(list: Blocklist): Blocklist {
  const start = starts.get(list.id)
  if (start === undefined) return list
  const seconds = (Date.now() - start) / 1000
  if (seconds < 1) return { ...list, fetching: { step: 1, megabytes: 0, lines: 0 } }
  if (exampleState !== 'fine' && list.address === trackersAddress) {
    return stop({ ...list, problem: getTrackersProblem() })
  }
  if (!list.address.endsWith('.txt')) return stop({ ...list, problem: { kind: 'web page' } })
  if (seconds < 5) {
    const lines = Math.round((seconds - 1) * 7000)
    return { ...list, fetching: { step: 2, megabytes: Math.round(lines / 2400) / 10, lines } }
  }
  if (seconds < 6) return { ...list, fetching: { step: 3, megabytes: 1.2, lines: 28_000 } }
  return stop({ ...list, problem: undefined, updatedAt: Date.now(), names: list.names || 28_300 })
}

function stop(list: Blocklist): Blocklist {
  starts.delete(list.id)
  return { ...list, fetching: undefined }
}

const listedNames = [
  { listId: 'ads', name: 'ads.example.com', coversSubdomains: true },
  { listId: 'ads', name: 'banner.example.org', coversSubdomains: true },
  { listId: 'trackers', name: 'metrics.example.com', coversSubdomains: false },
  { listId: 'trackers', name: 'telemetry.example.com', coversSubdomains: true },
  { listId: 'trackers', name: 'pixel.example.net', coversSubdomains: false },
  { listId: 'trackers', name: 'tracker.example.org', coversSubdomains: true },
  { listId: 'tv', name: 'telemetry.example.com', coversSubdomains: true },
]

// findListsFor returns the lists that apply only to a client group, or not to it.
export function findListsFor(groupId: string) {
  return lists.filter(({ appliesTo, clients }) => {
    return appliesTo !== 'everyone' && clients.some((client) => client.kind === 'group' && client.id === groupId)
  })
}

// findOnBlocklists is what the server does for a query.
export function findOnBlocklists(name: string, client: ReturnType<typeof describeClient>) {
  return listedNames
    .filter((entry) => name === entry.name || (entry.coversSubdomains && name.endsWith(`.${entry.name}`)))
    .flatMap(({ listId, name: entry, coversSubdomains }) => {
      const list = lists.find((candidate) => candidate.id === listId)
      if (!list?.isOn) return []
      const isNamed = list.clients.some(
        (other) =>
      other.kind === 'group'
        ? client.groups.some((group) => group.id === other.id)
        : 'prefix' in other && other.prefix === client.address,
      )
      if (list.appliesTo !== 'everyone' && isNamed !== (list.appliesTo === 'only')) return []
      return [{ id: listId, name: list.name, entry, coversSubdomains }]
    })
}
