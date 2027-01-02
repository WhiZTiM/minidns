import type { Component } from 'svelte'
import AllowedNamesPage from './pages/allowed-names/AllowedNamesPage.svelte'
import ApiReferencePage from './pages/api/ApiReferencePage.svelte'
import Dashboard from './pages/dashboard/Dashboard.svelte'
import BlocklistsPage from './pages/blocklists/BlocklistsPage.svelte'
import ClientGroupsPage from './pages/client-groups/ClientGroupsPage.svelte'
import BlockingStep from './pages/setup/BlockingStep.svelte'
import JoinPage from './pages/setup/JoinPage.svelte'
import ResolverStep from './pages/setup/ResolverStep.svelte'
import UserStep from './pages/setup/UserStep.svelte'
import ZonePage from './pages/local-dns/ZonePage.svelte'
import ZonesPage from './pages/local-dns/ZonesPage.svelte'
import UpstreamsPage from './pages/upstreams/UpstreamsPage.svelte'
import LookupPage from './pages/lookup/LookupPage.svelte'
import ClusterPage from './pages/cluster/ClusterPage.svelte'
import HealthPage from './pages/health/HealthPage.svelte'
import SettingsPage from './pages/settings/SettingsPage.svelte'
import TokensPage from './pages/users/TokensPage.svelte'
import UsersPage from './pages/users/UsersPage.svelte'
import NotFound from './pages/NotFound.svelte'
import QueryLogPage from './pages/query-log/QueryLogPage.svelte'

interface Route {
  // ":id" is a prop of the page, and "/:id?" may be missing: the page is the same with and without its drawer.
  path: string
  page: Component<any>
  // Shown without the navigation.
  hasOwnFrame?: boolean
}

// The first that fits is used.
const routes: Route[] = [
  { path: '/setup', page: UserStep, hasOwnFrame: true },
  { path: '/setup/join', page: JoinPage, hasOwnFrame: true },
  { path: '/setup/resolver', page: ResolverStep, hasOwnFrame: true },
  { path: '/setup/blocking', page: BlockingStep, hasOwnFrame: true },
  { path: '/', page: Dashboard },
  { path: '/health', page: HealthPage },
  { path: '/health/checks', page: HealthPage },
  { path: '/health/cluster', page: HealthPage },
  { path: '/query-log/:id?', page: QueryLogPage },
  { path: '/lookup', page: LookupPage },
  { path: '/blocklists/add', page: BlocklistsPage },
  { path: '/blocklists/:id?', page: BlocklistsPage },
  { path: '/blocklists/:id/address', page: BlocklistsPage },
  { path: '/allowed-names/:part?', page: AllowedNamesPage },
  { path: '/allowed-names/names/:id', page: AllowedNamesPage },
  { path: '/client-groups/add', page: ClientGroupsPage },
  { path: '/client-groups/:id?', page: ClientGroupsPage },
  { path: '/upstreams', page: UpstreamsPage },
  { path: '/upstreams/resolvers/:id', page: UpstreamsPage },
  { path: '/upstreams/groups/:id', page: UpstreamsPage },
  { path: '/upstreams/rules/:id?', page: UpstreamsPage },
  { path: '/local-dns', page: ZonesPage },
  { path: '/local-dns/add-zone', page: ZonesPage },
  { path: '/local-dns/add-name', page: ZonesPage },
  { path: '/local-dns/:zone', page: ZonePage },
  { path: '/local-dns/:zone/settings', page: ZonePage },
  { path: '/local-dns/:zone/add-name', page: ZonePage },
  { path: '/local-dns/:zone/names/:name', page: ZonePage },
  { path: '/cluster', page: ClusterPage },
  { path: '/cluster/weights', page: ClusterPage },
  { path: '/cluster/conflicts', page: ClusterPage },
  { path: '/cluster/add-node', page: ClusterPage },
  { path: '/cluster/nodes/:node', page: ClusterPage },
  { path: '/api-docs/:id?', page: ApiReferencePage },
  { path: '/settings', page: SettingsPage },
  { path: '/settings/keys', page: SettingsPage },
  { path: '/settings/password', page: SettingsPage },
  { path: '/settings/users/:name?', page: UsersPage },
  { path: '/settings/add-user', page: UsersPage },
  { path: '/settings/tokens/:id?', page: TokensPage },
  { path: '/settings/add-token', page: TokensPage },
]

export function findPage(path: string): Omit<Route, 'path'> & { params: Record<string, string | undefined> } {
  for (const { path: pattern, ...route } of routes) {
    const params = readParams(pattern, path)
    if (params) return { ...route, params }
  }
  return { page: NotFound, params: {} }
}

function readParams(pattern: string, path: string) {
  const expression = pattern.replace(/\/:(\w+)\?/g, '(?:/(?<$1>[^/]+))?').replace(/\/:(\w+)/g, '/(?<$1>[^/]+)')
  const match = new RegExp(`^${expression}/?$`).exec(path)
  if (!match) return undefined
  try {
    const params = Object.entries(match.groups ?? {})
    return Object.fromEntries(params.map(([name, value]) => [name, value && decodeURIComponent(value)]))
  } catch {
    // The address has a "%" that means nothing.
    return undefined
  }
}
