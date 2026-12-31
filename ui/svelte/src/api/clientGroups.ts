import { answerRead, ApiError, confirmWrite } from './api'
import { findListsFor } from './blocklists'
import { describeClient, isWithin, known, makeGroup } from './clients'
import { findFiltersFor } from './filters'
import { topClients } from './stats'
import { findRulesFor } from './upstreams'
import { findAnswersFor } from './zones'

export interface GroupSettings {
  name: string
  // Addresses and ranges.
  prefixes: string[]
}

export interface ClientGroup extends GroupSettings {
  // It never changes.
  id: string
  // Seen today.
  deviceCount: number
  uses: GroupUse[]
  overlaps: Overlap[]
}

export type GroupUse =
  | { kind: 'local name'; zone: string; name: string; answer: number }
  | { kind: 'blocklist'; id: string; name: string; appliesTo: 'everyone' | 'except' | 'only' }
  | { kind: 'name by hand'; name: string; action: 'allow' | 'block' }
  | { kind: 'routing rule'; id: string; name: string }

// A part of a group that is in another one too.
export interface Overlap {
  prefix: string
  group: { id: string; name: string }
}

export interface PrefixCheck {
  overlaps: Overlap[]
  // Devices of the group ask over IPv6 too, but only its IPv4 addresses are known.
  isIPv6Missing: boolean
}

export interface UngroupedDevice {
  name?: string
  address: string
  // Today.
  queries: number
}

export async function getClientGroups(): Promise<{ groups: ClientGroup[]; ungrouped: UngroupedDevice[] }> {
  const groups = known.groups
    .map((group) => ({ ...group, uses: findUses(group.id), overlaps: findOverlaps(group.prefixes, group.id) }))
    .toSorted((one, other) => one.name.localeCompare(other.name))
  const ungrouped = topClients.filter(({ address }) => describeClient(address).groups.length === 0)
  return answerRead({ groups, ungrouped })
}

// checkPrefixes is about addresses that may not be saved yet. The tablet of the Kids has been seen on IPv6.
export async function checkPrefixes(prefixes: string[], id?: string): Promise<PrefixCheck> {
  const isIPv6Missing = id === 'kids' && prefixes.length > 0 && !prefixes.some((prefix) => prefix.includes(':'))
  return answerRead({ overlaps: findOverlaps(prefixes, id), isIPv6Missing })
}

export async function addClientGroup(settings: GroupSettings) {
  await confirmWrite()
  check(settings)
  const id = crypto.randomUUID()
  known.groups = [...known.groups, makeGroup(id, settings.name, settings.prefixes)]
}

export async function updateClientGroup(id: string, settings: GroupSettings) {
  await confirmWrite()
  check(settings, id)
  const changed = makeGroup(id, settings.name, settings.prefixes)
  known.groups = known.groups.map((group) => (group.id === id ? changed : group))
}

export async function deleteClientGroup(id: string) {
  await confirmWrite()
  if (findUses(id).length > 0) throw new ApiError('in_use', 'Not deleted. Something uses this group now.')
  known.groups = known.groups.filter((group) => group.id !== id)
}

function findUses(id: string): GroupUse[] {
  return [
    ...findAnswersFor(id).map((use) => ({ kind: 'local name' as const, ...use })),
    ...findListsFor(id).map(({ id, name, appliesTo }) => ({ kind: 'blocklist' as const, id, name, appliesTo })),
    ...findFiltersFor(id).map(({ name, action }) => ({ kind: 'name by hand' as const, name, action })),
    ...findRulesFor(id).map((rule) => ({ kind: 'routing rule' as const, ...rule })),
  ]
}

function findOverlaps(prefixes: string[], id?: string): Overlap[] {
  const others = known.groups.filter((group) => group.id !== id)
  return prefixes.flatMap((prefix) =>
    others
      .filter((group) => group.prefixes.some((other) => isWithin(prefix, other)))
      .map((group) => ({ prefix, group: { id: group.id, name: group.name } })),
  )
}

function check({ name, prefixes }: GroupSettings, id?: string) {
  const fields: Record<string, string> = {}
  const isTaken = known.groups.some((other) => other.id !== id && other.name.toLowerCase() === name.toLowerCase())
  if (!name) fields.name = 'Give the group a name.'
  else if (isTaken) fields.name = `There is a group ${name} already.`
  if (prefixes.length === 0) fields.clients = 'Add at least one address or device.'
  if (Object.keys(fields).length === 0) return
  throw new ApiError('validation_failed', 'Not saved. Correct the marked fields.', fields)
}
