// Mock data that the redesigned dashboard needs beyond mock.ts. Nothing here comes from a real network.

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

export const lastAsked = { minutesAgo: 3, client: 'Office laptop' }

export const minutesSinceAnswer = { 'nas-1': 4 }

export const allNodesAnswering: ClusterNode[] = [
  { name: 'pi-1', role: 'Primary', queries: 27840 },
  { name: 'pi-2', role: 'Standby', queries: 14960 },
  { name: 'nas-1', role: 'Standby', queries: 5410 },
]

export function getMockState(): MockState {
  const state = new URLSearchParams(location.search).get('state')
  return state === 'fine' || state === 'fresh' ? state : 'degraded'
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
