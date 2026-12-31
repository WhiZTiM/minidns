import type { ExplainedQuery } from '../dns/queries'
import { answerRead, ApiError, exampleState, firstQueriesFrom } from './api'
import { explain } from './lookup'

export type ResultKind = 'blocked' | 'local' | 'cache' | 'upstream' | 'failed'

export interface Query {
  id: string
  time: number
  node: string
  client: { address: string; name?: string }
  name: string
  result: ResultKind
  // The blocklist or the resolver. Left out if it was blocked by hand.
  by?: string
  // By hand, so that no blocklist was asked.
  isAllowed: boolean
  // Left out if it was blocked.
  tookMs?: number
}

export interface RecordedQuery extends Query {
  // The reason at that time.
  explained: ExplainedQuery
}

export interface QueryFilter {
  node: string
  result?: ResultKind | 'allowed'
  client?: string
  // A part of the name.
  name?: string
  // The blocklist that blocked it.
  list?: string
  // Only those that came after this time, or before it.
  after?: number
  before?: number
}

export interface QueryLog {
  // The newest first.
  queries: Query[]
  hasOlder: boolean
  rememberedSince: number
}

// What a new installation shows until the dashboard is opened.
export interface FirstQueries {
  // The oldest first.
  queries: Query[]
  count: number
  // Every query comes from this address, because a router asks for its devices.
  onlySource?: string
}

export type BlockedForDevice = Pick<Query, 'name' | 'time'>

const pageSize = 20
const minute = 60_000
const start = Date.now()
const rememberedSince = start - 38 * minute

// Where the answer came from, if the name was neither blocked nor local.
type Source = 'cache' | 'failed' | 'upstream'
type Example = [secondsAgo: number, address: string, name: string, source?: Source, tookMs?: number]
const [tv, tablet, laptop, phone, unnamed] = ['192.0.2.70', '192.0.2.31', '192.0.2.22', '192.0.2.40', '192.0.2.21']
const examples: Example[] = [
  [0, tv, 'ads.example.com'],
  [0, tablet, 'news.example.net'],
  [1, laptop, 'mail.example.org', 'upstream', 18],
  [3, phone, 'nas.home.example.com'],
  [4, tv, 'metrics.example.com'],
  [6, unnamed, 'images.example.net', 'upstream', 24],
  [9, laptop, 'slow.example.org', 'failed', 2000],
  [12, phone, 'www.example.org'],
  [15, tablet, 'printer.home.example.com'],
  [17, tv, 'video.example.com'],
  [20, laptop, 'www.example.net', 'upstream', 16],
  [23, tv, 'telemetry.example.com'],
  [26, unnamed, 'time.example.org'],
  [27, phone, 'pixel.example.net'],
  [31, tablet, 'shop.example.com', 'upstream', 21],
  [36, laptop, 'nas.home.example.com'],
  [38, tv, 'ads.example.com'],
  [45, phone, 'mail.example.org'],
  [49, unnamed, 'news.example.net'],
  [56, tablet, 'banner.example.org'],
]
const router = '192.0.2.1'
const blockedForDevice: BlockedForDevice[] = [
  { name: 'metrics.example.com', time: start - 1.5 * minute },
  { name: 'ads.example.com', time: start - 3.5 * minute },
  { name: 'pixel.example.net', time: start - 8.5 * minute },
]

let count = 0
let queries: RecordedQuery[] = []
if (exampleState !== 'fresh' && exampleState !== 'empty') queries = makeLog()
let lastArrival = start

// The same examples again and again, back to where the memory of the node ends.
function makeLog(): RecordedQuery[] {
  const rounds = Array.from({ length: 38 }, (_, round) =>
    examples.flatMap((example) => makeQueries(example, start - round * minute - example[0] * 1000)),
  )
  const blocked = blockedForDevice.flatMap(({ name, time }) => makeQueries([0, laptop, name], time))
  return [...rounds.flat(), ...blocked].sort((one, other) => other.time - one.time)
}

// Each node has the same ones.
function makeQueries(example: Example, time: number) {
  return ['pi-1', 'pi-2'].map((node) => makeQuery(example, time, node))
}

function makeQuery(example: Example, time: number, node: string): RecordedQuery {
  const [, address, name, source = 'cache', tookMs = 0] = example
  count += 1
  const explained = explain(name, address)
  const { client, decidedBy, byHand, lists, upstream } = explained
  if (upstream && source === 'cache') upstream.isFromCache = true
  if (upstream && source === 'failed') upstream.failedAfterMs = tookMs
  if (upstream && source === 'upstream') {
    upstream.answer = { resolver: upstream.resolvers[0], tookMs, values: ['198.51.100.7'] }
  }
  const isBlocked = decidedBy === 'blocklist' || byHand?.decision === 'block'
  return {
    id: String(count),
    time,
    node,
    client: { address, name: client.name },
    name,
    result: isBlocked ? 'blocked' : decidedBy === 'local name' ? 'local' : source,
    by: isBlocked ? lists[0]?.name : upstream?.answer?.resolver,
    isAllowed: byHand?.decision === 'allow',
    tookMs: isBlocked ? undefined : tookMs,
    explained,
  }
}

// The first queries arrive a moment after the dashboard has asked for its numbers.
let firstArrival: number | undefined

export function countFirstQueries() {
  addFirstQueries()
  if (queries.length === 0) return 0
  return firstQueriesFrom === 'router' ? 214 : 3
}

export function getFirstClient() {
  return { name: 'Unnamed device', address: firstQueriesFrom === 'router' ? router : unnamed }
}

function addFirstQueries() {
  if (!firstQueriesFrom || queries.length > 0) return
  const now = Date.now()
  firstArrival ??= now + 1500
  if (now < firstArrival) return
  const { address } = getFirstClient()
  const first: Example[] = [
    [4, address, 'www.example.com', 'upstream', 18],
    [3, address, 'time.example.org', 'upstream', 22],
    [0, address, 'www.example.com'],
  ]
  queries = first.map((example) => makeQuery(example, now - example[0] * 1000, 'pi-2')).reverse()
}

export async function getFirstQueries(): Promise<FirstQueries> {
  return answerRead({
    queries: queries.toReversed().slice(0, 3),
    count: countFirstQueries(),
    onlySource: firstQueriesFrom === 'router' ? router : undefined,
  })
}

// One arrives every 3 seconds.
function addArrivals() {
  while (queries.length > 0 && lastArrival + 3000 < Date.now()) {
    lastArrival += 3000
    queries = [...makeQueries(examples[(count / 2) % examples.length], lastArrival), ...queries]
  }
}

export async function getQueryLog(filter: QueryFilter): Promise<QueryLog> {
  addFirstQueries()
  if (!firstQueriesFrom) addArrivals()
  if (filter.node === 'nas-1') throw new ApiError('node_unreachable', 'nas-1 has not answered for 4 minutes.')
  const found = queries.filter((query) => fits(query, filter))
  return answerRead({ queries: found.slice(0, pageSize), hasOlder: found.length > pageSize, rememberedSince })
}

export async function getQuery(id: string): Promise<RecordedQuery | undefined> {
  return answerRead(queries.find((query) => query.id === id))
}

// getBlockedForDevice returns what was blocked for one device in the last 10 minutes.
export async function getBlockedForDevice(): Promise<BlockedForDevice[]> {
  return answerRead(exampleState === 'fine' || queries.length === 0 ? [] : blockedForDevice)
}

function fits(query: Query, { node, result, client, name, list, after = 0, before = Infinity }: QueryFilter) {
  if (query.node !== node || query.time <= after || query.time >= before) return false
  if (result && (result === 'allowed' ? !query.isAllowed : query.result !== result)) return false
  if (list && query.by !== list) return false
  return (!client || query.client.address === client) && (!name || query.name.includes(name.toLowerCase()))
}
