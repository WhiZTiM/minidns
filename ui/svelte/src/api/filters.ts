// The names that were allowed or blocked by hand.
import { answerRead, ApiError, confirmWrite, exampleState } from './api'
import { describeClient, getKnownClients } from './clients'

export interface Filter {
  id: string
  name: string
  action: 'allow' | 'block'
  coversSubdomains: boolean
  // Without a group it is for everyone.
  group?: { id: string; name: string }
  addedAt: number
  addedBy: string
  // How often it was asked for in the last 24 hours.
  queries: number
}

interface FilterChoice {
  coversSubdomains: boolean
  // Without a group it is for everyone.
  groupId?: string
}

export type NewFilter = Pick<Filter, 'name' | 'action'> & FilterChoice

const day = 24 * 60 * 60_000
const kids = { id: 'kids', name: 'Kids' }
const tvs = { id: 'tvs', name: 'TVs' }

let filters: Filter[] = [
  example('cdn.example.net', 'allow', 3, 'ada', 412),
  example('shop.example.com', 'allow', 14, 'ada', 38),
  { ...example('video.example.com', 'allow', 21, 'ada', 1906), coversSubdomains: true, group: tvs },
  example('login.example.org', 'allow', 61, 'sam', 12),
  { ...example('updates.example.net', 'allow', 64, 'sam', 0), coversSubdomains: true },
  { ...example('pay.example.com', 'allow', 152, 'ada', 4), group: kids },
  { ...example('games.example.com', 'block', 1, 'ada', 260), coversSubdomains: true, group: kids },
  example('tracker.example.org', 'block', 122, 'sam', 17),
]
if (exampleState === 'empty' || exampleState === 'fresh') filters = []

function example(name: string, action: Filter['action'], days: number, addedBy: string, queries: number): Filter {
  const addedAt = Date.now() - days * day
  return { id: `${action} ${name}`, name, action, coversSubdomains: false, addedAt, addedBy, queries }
}

export async function getFilters(): Promise<Filter[]> {
  return answerRead(filters)
}

export async function addFilter({ groupId, ...filter }: NewFilter): Promise<Filter> {
  await confirmWrite()
  if (!filter.name) refuse('Type a name.')
  const isName = /^(\*\.)?([a-z0-9_-]{1,63}\.)*[a-z0-9_-]{1,63}$/i.test(filter.name)
  if (!isName || filter.name.length > 253) {
    refuse('This is not a name. Leave out https:// and everything after the name.')
  }
  const name = filter.name.toLowerCase()
  const same = filters.find((other) => other.name === name && other.group?.id === groupId)
  if (same) refuse(`${name} is ${same.action === 'allow' ? 'allowed' : 'blocked'} already.`)
  const added = { ...filter, id: crypto.randomUUID(), name, group: await findGroup(groupId) }
  filters = [{ ...added, addedAt: Date.now(), addedBy: 'ada', queries: 0 }, ...filters]
  return filters[0]
}

export async function updateFilter(id: string, { coversSubdomains, groupId }: FilterChoice): Promise<Filter> {
  await confirmWrite()
  const old = filters.find((filter) => filter.id === id)!
  const same = filters.find((other) => other.id !== id && other.name === old.name && other.group?.id === groupId)
  if (same) {
    const groupError = `For them the name is ${same.action === 'allow' ? 'allowed' : 'blocked'} already.`
    throw new ApiError('validation_failed', 'Not saved.', { groupId: groupError })
  }
  const updated = { ...old, coversSubdomains, group: await findGroup(groupId) }
  filters = filters.map((filter) => (filter.id === id ? updated : filter))
  return updated
}

async function findGroup(id?: string) {
  const group = (await getKnownClients()).groups.find((known) => known.id === id)
  return group && { id: group.id, name: group.name }
}

export async function removeFilter(id: string) {
  await confirmWrite()
  filters = filters.filter((filter) => filter.id !== id)
}

// findFiltersFor returns those that are only for a client group.
export function findFiltersFor(groupId: string) {
  return filters.filter(({ group }) => group?.id === groupId)
}

function refuse(name: string): never {
  throw new ApiError('validation_failed', 'Not saved. Correct the name.', { name })
}

// findFilter is what the server does for a query. The filter of the longest name wins.
export function findFilter(name: string, client: ReturnType<typeof describeClient>): Filter | undefined {
  return filters
    .filter((filter) => name === filter.name || (filter.coversSubdomains && name.endsWith(`.${filter.name}`)))
    .filter(({ group }) => !group || client.groups.some((other) => other.id === group.id))
    .sort((one, other) => other.name.length - one.name.length)[0]
}
