// Mock data for the dashboard. Nothing here comes from a real network.

export type Range = '24h' | '7d'
export type NodeName = 'all' | 'pi-1' | 'pi-2'

export interface Bucket {
  time: string
  answered: number
  blocked: number
}

export interface BlockedName {
  name: string
  queries: number
  list: string
  entry: string
}

export interface Client {
  name: string
  address: string
  queries: number
}

export interface ClusterNode {
  name: string
  role: 'Primary' | 'Standby'
  queries: number | null // Null if the node did not answer.
}

export interface Dashboard {
  queries: number
  clients: number
  blocked: number
  cacheShare: number
  cacheUsedMB: number
  cacheSizeMB: number
  answerMs: number
  upstreamMs: number
  buckets: Bucket[]
  topBlocked: BlockedName[]
  topClients: Client[]
}

export const nodes: ClusterNode[] = [
  { name: 'pi-1', role: 'Primary', queries: 31020 },
  { name: 'pi-2', role: 'Standby', queries: 17190 },
  { name: 'nas-1', role: 'Standby', queries: null },
]

export const problems = [
  { id: 'node', severity: 'major', text: 'nas-1 unreachable for 4 minutes' },
  { id: 'list', severity: 'minor', text: 'List "Trackers" is 9 days old' },
] as const

export const clients: Client[] = [
  { name: 'Living room TV', address: '192.0.2.70', queries: 12870 },
  { name: 'Unnamed device', address: '192.0.2.21', queries: 9431 },
  { name: 'Office laptop', address: '192.0.2.22', queries: 7020 },
  { name: 'Kitchen tablet', address: '192.0.2.31', queries: 5210 },
  { name: 'Phone', address: '192.0.2.40', queries: 4388 },
  { name: 'Printer', address: '2001:db8::50', queries: 212 },
]

const blockedNames: BlockedName[] = [
  { name: 'ads.example.com', queries: 1204, list: 'Ads', entry: '||ads.example.com^' },
  { name: 'metrics.example.com', queries: 911, list: 'Trackers', entry: 'metrics.example.com' },
  { name: 'telemetry.example.com', queries: 640, list: 'Trackers', entry: '||telemetry.example.com^' },
  { name: 'pixel.example.net', queries: 388, list: 'Trackers', entry: 'pixel.example.net' },
  { name: 'banner.example.org', queries: 171, list: 'Ads', entry: '||banner.example.org^' },
]

const share: Record<NodeName, number> = { all: 1, 'pi-1': 31020 / 48210, 'pi-2': 17190 / 48210 }

// getDashboard always returns the same numbers for the same arguments.
export function getDashboard(node: NodeName, range: Range): Dashboard {
  const factor = share[node] * (range === '7d' ? 6.6 : 1)
  const scale = (n: number) => Math.round(n * factor)
  const buckets = Array.from({ length: 48 }, (_, i): Bucket => {
    const wave = 0.55 + 0.45 * Math.sin((i / 48) * 2 * Math.PI + 1.2) + 0.12 * Math.sin(i * 1.9)
    const total = Math.max(120, 1004 * wave * 1.8)
    const minutes = 14 * 60 + i * 30
    return {
      time: range === '24h' ? `${String(Math.floor(minutes / 60) % 24).padStart(2, '0')}:${i % 2 ? '30' : '00'}` : `Day ${Math.floor(i / 7) + 1}`,
      answered: scale(total * 0.81),
      blocked: scale(total * 0.19),
    }
  })
  return {
    queries: scale(48210),
    clients: node === 'pi-2' ? 14 : 21,
    blocked: scale(9114),
    cacheShare: 0.61,
    cacheUsedMB: 48,
    cacheSizeMB: 48,
    answerMs: 0.4,
    upstreamMs: 14,
    buckets,
    topBlocked: blockedNames.map((b) => ({ ...b, queries: scale(b.queries) })),
    topClients: clients.slice(0, 5).map((c) => ({ ...c, queries: scale(c.queries) })),
  }
}
