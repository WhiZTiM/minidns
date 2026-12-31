import { answerRead, exampleState } from './api'
import { getCluster } from './cluster'
import { countFirstQueries, getFirstClient } from './querylog'

export type Range = '24h' | '7d'
export type NodeName = 'all' | 'pi-1' | 'pi-2'

interface Bucket {
  time: string
  answered: number
  blocked: number
}

export interface Stats {
  queries: number
  clients: number
  // How they were answered. The three add up to all queries.
  answers: { cache: number; upstream: number; blocked: number }
  cacheUsedMB: number
  cacheSizeMB: number
  answerMs: number
  upstreamMs: number
  buckets: Bucket[]
  topBlocked: { name: string; list: string; queries: number }[]
  topClients: { name: string; address: string; queries: number }[]
  // Of every node that answered, whichever node was asked for.
  queriesByNode: Record<string, number>
  // The nodes that the numbers do not cover.
  missing: string[]
}

const topBlocked = [
  { name: 'ads.example.com', queries: 1204, list: 'Ads' },
  { name: 'metrics.example.com', queries: 911, list: 'Trackers' },
  { name: 'telemetry.example.com', queries: 640, list: 'Trackers' },
  { name: 'pixel.example.net', queries: 388, list: 'Trackers' },
  { name: 'banner.example.org', queries: 171, list: 'Ads' },
]

export const topClients = [
  { name: 'Living room TV', address: '192.0.2.70', queries: 12870 },
  { name: 'Unnamed device', address: '192.0.2.21', queries: 9431 },
  { name: 'Office laptop', address: '192.0.2.22', queries: 7020 },
  { name: 'Kitchen tablet', address: '192.0.2.31', queries: 5210 },
  { name: 'Phone', address: '192.0.2.40', queries: 4388 },
]

const total = 48210
const share: Record<NodeName, number> = { all: 1, 'pi-1': 31020 / total, 'pi-2': 17190 / total }

export async function getStats({ node, range }: { node: NodeName; range: Range }): Promise<Stats> {
  const period = range === '7d' ? 6.6 : 1
  const { nodes } = await getCluster()
  const missing = nodes.filter((other) => other.silentMinutes !== undefined).map(({ name }) => name)
  const isNew = exampleState === 'fresh'
  const factor = isNew ? countFirstQueries() / total : share[node] * period
  const queries = Math.round(total * factor)
  const blocked = isNew ? 0 : Math.round(9114 * factor)
  const cache = Math.round(queries * 0.61)
  return answerRead({
    queries,
    clients: isNew ? 1 : node === 'pi-2' ? 14 : 21,
    answers: { cache, upstream: queries - cache - blocked, blocked },
    cacheUsedMB: 48,
    cacheSizeMB: 48,
    answerMs: 0.4,
    upstreamMs: 14,
    buckets: getBuckets(range, factor),
    topBlocked: isNew ? [] : scale(topBlocked, factor),
    topClients: isNew ? [{ ...getFirstClient(), queries }] : scale(topClients, factor),
    queriesByNode: isNew ? { [nodes[0].name]: queries } : countByNode(missing, period),
    missing,
  })
}

// Of the nodes that answered.
function countByNode(missing: string[], period: number) {
  const counts = missing.includes('nas-1')
    ? { 'pi-1': 31020, 'pi-2': 17190 }
    : { 'pi-1': 27840, 'pi-2': 14960, 'nas-1': 5410 }
  return Object.fromEntries(Object.entries(counts).map(([name, count]) => [name, Math.round(count * period)]))
}

function scale<Row extends { queries: number }>(rows: Row[], factor: number) {
  return rows.map((row) => ({ ...row, queries: Math.round(row.queries * factor) }))
}

function getBuckets(range: Range, factor: number): Bucket[] {
  return Array.from({ length: 48 }, (_, index) => {
    const wave = 0.55 + 0.45 * Math.sin((index / 48) * 2 * Math.PI + 1.2) + 0.12 * Math.sin(index * 1.9)
    const queries = Math.max(120, 1004 * wave * 1.8)
    const hour = Math.floor(14 + index / 2) % 24
    const clock = `${String(hour).padStart(2, '0')}:${index % 2 ? '30' : '00'}`
    return {
      time: range === '24h' ? clock : `Day ${Math.floor(index / 7) + 1}`,
      answered: Math.round(queries * 0.81 * factor),
      blocked: Math.round(queries * 0.19 * factor),
    }
  })
}
