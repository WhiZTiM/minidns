// Mock data that the redesigned dashboard needs beyond mock.ts. Nothing here comes from a real network.

import type { ExplainedQuery } from './dns/queries'
import { getDashboard, nodes, type ClusterNode, type Dashboard, type NodeName, type Range } from './mock'

// Chosen in the address, such as /?state=fresh, so that each state can be looked at. The default is 'degraded'.
export type MockState = 'degraded' | 'fine' | 'fresh'

export const user = { name: 'ada', role: 'root' }

export const servedBy = { name: 'pi-2', role: 'Standby', primary: 'pi-1', version: '0.3.0', address: '192.0.2.2' }

export const thisDevice = {
  name: 'Office laptop',
  address: '192.0.2.22',
  recentlyBlocked: [
    { name: 'metrics.example.com', minutesAgo: 1 },
    { name: 'ads.example.com', minutesAgo: 3 },
    { name: 'pixel.example.net', minutesAgo: 8 },
  ],
}

export const lastAsked = { minutesAgo: 3 }

export const groups = [
  { id: 'kids', name: 'Kids' },
  { id: 'tvs', name: 'TVs' },
]

export const minutesSinceAnswer = { 'nas-1': 4 }

const allNodesAnswering: ClusterNode[] = [
  { name: 'pi-1', role: 'Primary', queries: 27840 },
  { name: 'pi-2', role: 'Standby', queries: 14960 },
  { name: 'nas-1', role: 'Standby', queries: 5410 },
]

export function getMockState(): MockState {
  const state = new URLSearchParams(location.search).get('state')
  return state === 'fine' || state === 'fresh' ? state : 'degraded'
}

// describeServer says which node shows the page. A fresh installation has only one.
export function describeServer(state: MockState): string[] {
  const version = `Version ${servedBy.version}`
  if (state === 'fresh') return [version]
  return [`Served by ${servedBy.name}, a standby.`, `The primary is ${servedBy.primary}.`, version]
}

export function explainBlocked(name: string): ExplainedQuery | undefined {
  const blocked = getDashboard('all', '24h').topBlocked.find((candidate) => candidate.name === name)
  if (!blocked) return undefined
  return {
    name,
    client: { address: thisDevice.address, name: thisDevice.name, groups: [] },
    decidedBy: 'blocklist',
    // An entry such as ||ads.example.com^ covers the names below it too.
    lists: [
      {
        name: blocked.list,
        entry: blocked.entry.replace(/^\|\||\^$/g, ''),
        coversSubdomains: blocked.entry.startsWith('||'),
      },
    ],
  }
}

export function allowByHand(query: ExplainedQuery, groupId?: string): ExplainedQuery {
  const clients = groups.find((group) => group.id === groupId)?.name ?? 'everyone'
  return {
    ...query,
    decidedBy: 'decision by hand',
    byHand: { decision: 'allow', clients, decidedBy: user.name },
    upstream: 'Not asked yet',
  }
}

export function getNodes(state: MockState): ClusterNode[] {
  return state === 'fine' ? allNodesAnswering : nodes
}

export interface Answers {
  cache: number
  upstream: number
  blocked: number
}

// getAnswers splits the queries by how they were answered. The three always add up to all queries.
export function getAnswers(dashboard: Dashboard): Answers {
  const cache = Math.round(dashboard.queries * dashboard.cacheShare)
  return {
    cache,
    upstream: dashboard.queries - cache - dashboard.blocked,
    blocked: dashboard.blocked,
  }
}

export { getDashboard }
export type { Dashboard, NodeName, Range }
