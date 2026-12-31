import type { ExplainedLocalName } from '../dns/queries'
import { answerRead, ApiError, confirmWrite, exampleState } from './api'
import { addExampleGroups, known } from './clients'
import { checkExampleDraft, decide, exampleNames, exampleZones, findPublicName } from './exampleZones'
import { getMe } from './session'

export interface Zone {
  name: string
  // What happens to a name in the zone that is not listed.
  unlisted: Unlisted
  // In seconds, for names that do not set their own.
  ttl: number
}

export type Unlisted = 'forward' | 'not_found'

export type RecordType = 'A' | 'AAAA' | 'CNAME' | 'TXT' | 'MX' | 'SRV'

// Tried in their order. The first one that fits the client is used.
export interface Answer {
  // Keys of client groups, addresses and ranges. Left out, it fits everyone, and can only be the last.
  // In a draft it may be empty. Then it fits nobody.
  clients?: string[]
  // Instead of records.
  action?: 'nxdomain' | 'nodata' | 'forward'
  // The values as in a zone file: "10 mail.example.org" for MX.
  records?: Partial<Record<RecordType, string[]>>
}

export interface NameBody {
  ttl?: number
  answers: Answer[]
  newClientGroups?: Record<string, { name: string; prefixes: string[] }>
}

export interface LocalName {
  // The full name.
  name: string
  ttl?: number
  answers: Answer[]
  version: string
  changedBy: string
  changedAt: number
}

// What a client would get. The answer is its place in the list.
export interface ClientOutcome {
  address: string
  // The names of its groups, the closest first.
  groups: string[]
  answer: number
}

export type DraftWarning =
  // Every client of the answer is covered by an earlier one. The address is one of them.
  | { kind: 'never_used'; answer: number; coveredBy: number; address: string }
  // The clients of the group also ask over IPv6, but it has IPv4 addresses only.
  | { kind: 'ipv4_only'; answer: number; group: string }
  // Every query comes from one address, so that clients cannot be told apart.
  | { kind: 'one_source'; address: string }

// The answer of POST /dns/lookup to a draft. The browser never works out itself who gets which answer.
export interface DraftCheck {
  client: ClientOutcome
  // One client of each answer that is used.
  examples: ClientOutcome[]
  warnings: DraftWarning[]
}

// Whether a zone would hide names that exist on the internet, found out with one ordinary lookup.
export interface PublicCheck {
  // Left out if the lookup could not be made.
  isPublic?: boolean
  // A public name in the zone that would stop working.
  example?: string
}

const isEmpty = exampleState === 'empty' || exampleState === 'fresh'
let zones: Zone[] = isEmpty ? [] : exampleZones
let names: LocalName[] = isEmpty ? [] : exampleNames
let isConflictDue = exampleState === 'conflict'

export async function getZones(): Promise<(Zone & { nameCount: number })[]> {
  return answerRead(zones.map((zone) => ({ ...zone, nameCount: listNames(zone.name).length })))
}

export async function getZone(name: string): Promise<Zone> {
  return answerRead(findZone(name))
}

export async function getNames(zone: string): Promise<LocalName[]> {
  return answerRead(listNames(zone))
}

export async function getName(name: string): Promise<LocalName> {
  return answerRead(findName(name))
}

export async function checkPublic(zone: string): Promise<PublicCheck> {
  if (exampleState === 'offline') return answerRead({})
  const example = findPublicName(zone)
  return answerRead({ isPublic: example !== undefined, example })
}

export async function addZone(zone: Zone) {
  await confirmWrite()
  if (zones.some(({ name }) => name === zone.name)) {
    throw new ApiError('validation_failed', 'Not saved.', { name: 'This zone exists already.' })
  }
  zones = [...zones, zone]
}

export async function saveZone(changed: Zone) {
  await confirmWrite()
  zones = zones.map((zone) => (zone.name === changed.name ? changed : zone))
}

export async function deleteZone(name: string) {
  await confirmWrite()
  const deleted = listNames(name)
  names = names.filter((other) => !deleted.includes(other))
  zones = zones.filter((zone) => zone.name !== name)
}

// saveName writes every record of a name at once. The version is the one that was edited, or left out for a new name.
export async function saveName(name: string, body: NameBody, version?: string) {
  await confirmWrite()
  const saved = names.find((other) => other.name === name)
  if (saved && !version) {
    throw new ApiError('validation_failed', 'Not saved.', { name: 'This name exists already.' })
  }
  if (saved) checkVersion(saved, version)
  if (body.newClientGroups) addExampleGroups(body.newClientGroups)
  const next: LocalName = {
    name,
    ttl: body.ttl,
    answers: body.answers,
    version: `v${Number(saved?.version.slice(1) ?? 0) + 1}`,
    changedBy: 'ada',
    changedAt: Date.now(),
  }
  names = saved ? names.map((other) => (other === saved ? next : other)) : [...names, next]
}

export async function deleteName(name: string, version: string) {
  await confirmWrite()
  checkVersion(findName(name), version)
  names = names.filter((other) => other.name !== name)
}

// checkDraft asks what clients would get. Without a client it answers for the device that asks.
export async function checkDraft(body: NameBody, client?: string): Promise<DraftCheck> {
  const me = await getMe()
  return answerRead(checkExampleDraft(body, client ?? me.device.address))
}

// findLocalName is for a lookup. A client that gets the public answer has no local name.
export function findLocalName(name: string, client: { address: string }): ExplainedLocalName | undefined {
  const saved = names.find((other) => other.name === name)
  if (!saved) return undefined
  const used = decide(client.address, saved.answers).answer
  if (saved.answers[used].action === 'forward') return undefined
  const answers = saved.answers.map(({ clients, records = {} }) => ({
    clients: clients?.map(describeKey).join(', ') ?? (saved.answers.length === 1 ? 'Everyone' : 'Everyone else'),
    values: [...(records.CNAME ?? []), ...(records.A ?? []), ...(records.AAAA ?? [])],
  }))
  return { zone: findZoneOf(name, zones)!.name, answers, used }
}

// findAnswersFor returns the answers that name a client group.
export function findAnswersFor(groupId: string) {
  return names.flatMap(({ name, answers }) =>
    answers.flatMap(({ clients }, index) =>
      clients?.includes(groupId) ? [{ zone: findZoneOf(name, zones)!.name, name, answer: index + 1 }] : [],
    ),
  )
}

// A name belongs to the longest zone that it falls under.
export function findZoneOf<Named extends { name: string }>(name: string, all: Named[]): Named | undefined {
  return all
    .filter((zone) => name === zone.name || name.endsWith(`.${zone.name}`))
    .sort((one, other) => other.name.length - one.name.length)[0]
}

function describeKey(key: string) {
  return known.groups.find(({ id }) => id === key)?.name ?? key
}

function listNames(zone: string) {
  return names.filter(({ name }) => findZoneOf(name, zones)?.name === zone)
}

function findZone(name: string) {
  const zone = zones.find((other) => other.name === name)
  if (!zone) throw new ApiError('not_found', `There is no zone ${name}.`)
  return zone
}

function findName(name: string) {
  const found = names.find((other) => other.name === name)
  if (!found) throw new ApiError('not_found', `There is no name ${name}.`)
  return found
}

function checkVersion(saved: LocalName, version?: string) {
  if (isConflictDue) {
    isConflictDue = false
    Object.assign(saved, changeAsSam(saved))
  }
  if (saved.version === version) return
  throw new ApiError('version_mismatch', 'Someone else changed this name while you were editing.')
}

function changeAsSam({ answers }: LocalName): Partial<LocalName> {
  const last = answers.at(-1)!
  const tvs: Answer = { clients: ['tvs'], records: { A: ['192.0.2.12'] } }
  const changedAt = Date.now() - 2 * 60_000
  return { answers: [answers[0], tvs, last], ttl: 3600, version: 'v13', changedBy: 'sam', changedAt }
}
