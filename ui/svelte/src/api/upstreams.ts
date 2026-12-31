import { getClientChip, type Client } from '../dns/clients'
import { hasIPAddress, nameClients, nameRule, readHostName, type Protocol } from '../dns/upstreams'
import { answerRead, ApiError, confirmWrite, exampleState } from './api'
import { addExampleGroups, isWithin, type describeClient } from './clients'
import { getCluster } from './cluster'

// How a group chooses between its resolvers.
export type Strategy = 'fastest' | 'failover' | 'race' | 'rotate'

export interface ResolverSettings {
  name: string
  // For DNS over HTTPS a web address.
  address: string
  protocol: Protocol
  // Where the host name in the address is found. Empty if there is none.
  bootstrap: string
  groupId: string
}

export interface Resolver extends ResolverSettings {
  id: string
  // The primary comes first.
  seenBy: NodeView[]
}

export type NodeView = { node: string } & (
  | { state: 'answering'; tookMs: number }
  // The resolver does not answer this node.
  | { state: 'silent'; minutes: number }
  // The node itself does not answer.
  | { state: 'unknown'; minutes: number }
)

// What it takes to ask a resolver.
export type ResolverAddress = Pick<ResolverSettings, 'address' | 'protocol' | 'bootstrap'>

export interface GroupSettings {
  name: string
  strategy: Strategy
  // In their order.
  resolverIds: string[]
}

export interface UpstreamGroup {
  id: string
  name: string
  strategy: Strategy
  resolvers: Resolver[]
}

export interface RuleSettings {
  // Empty for any name.
  domain: string
  // Empty for everyone.
  clients: Client[]
  groupId: string
}

export interface RoutingRule extends RuleSettings {
  id: string
  // Clients who would go to another group, if this rule did not come first.
  overrides: { clients: string; group: string }[]
}

export interface Upstreams {
  groups: UpstreamGroup[]
  // In the order in which they are considered.
  rules: RoutingRule[]
  // The one for every name that no rule sends elsewhere.
  defaultId: string
  // After a change, until it is final. If DNS stops working before that, it is undone.
  watching?: { until: number; change: string }
}

interface SavedResolver extends ResolverSettings {
  id: string
  tookMs: number
}

const isSingle = exampleState === 'single' || exampleState === 'fresh' || exampleState === 'empty'
const isWatching = exampleState === 'watching'

let groups: Omit<UpstreamGroup, 'resolvers'>[] = [
  { id: 'default', name: 'Default', strategy: 'failover' },
  { id: 'office', name: 'Office VPN', strategy: 'fastest' },
  { id: 'family', name: 'Family filter', strategy: 'fastest' },
]
let resolvers: SavedResolver[] = [
  makeResolver('a', 'default', 'Resolver A', 'tls', 'dns.example.net', 14, '198.51.100.53'),
  isWatching
    ? makeResolver('b', 'default', 'Resolver B', 'plain', '2001:db8::54', 19)
    : makeResolver('b', 'default', 'Resolver B', 'plain', '2001:db8::53', 21),
  makeResolver('office', 'office', 'Office resolver', 'plain', '192.0.2.153', 32),
  makeResolver('filtering', 'family', 'Filtering', 'https', 'https://family.example.com/dns', 48, '198.51.100.80'),
]
let rules: (RuleSettings & { id: string })[] = [
  { id: 'corp', domain: 'corp.example.com', clients: [], groupId: 'office' },
  { id: 'kids', domain: '', clients: [{ kind: 'group', id: 'kids', name: 'Kids' }], groupId: 'family' },
]
let defaultId = 'default'
let watching: Upstreams['watching']

if (isSingle) {
  groups = groups.slice(0, 1)
  resolvers = resolvers.slice(0, 2)
}
if (exampleState === 'fresh') {
  resolvers = [makeResolver('router', 'default', 'Router or provider', 'plain', '192.0.2.1', 9)]
}
if (isSingle || exampleState === 'no-rules') rules = []
if (isWatching) watch('You changed Resolver B.')

function makeResolver(
  id: string, groupId: string, name: string, protocol: Protocol, address: string, tookMs: number, bootstrap = '',
): SavedResolver {
  return { id, groupId, name, protocol, address, tookMs, bootstrap }
}

export async function getUpstreams(): Promise<Upstreams> {
  const { nodes, primary } = await getCluster()
  const ordered = nodes.toSorted((one, other) => Number(other.name === primary) - Number(one.name === primary))
  const shown = groups.map((group) => ({
    ...group,
    resolvers: resolvers
      .filter(({ groupId }) => groupId === group.id)
      .map(({ tookMs, ...resolver }) => ({
        ...resolver,
        seenBy: ordered.map(({ name, silentMinutes }, index): NodeView => {
          if (silentMinutes) return { node: name, state: 'unknown', minutes: silentMinutes }
          if (exampleState === 'node' && resolver.id === 'b' && name === 'pi-2') {
            return { node: name, state: 'silent', minutes: 6 }
          }
          if (exampleState === 'down' && resolver.id === 'office') return { node: name, state: 'silent', minutes: 12 }
          return { node: name, state: 'answering', tookMs: tookMs + 3 * index }
        }),
      })),
  }))
  if (watching && watching.until < Date.now()) watching = undefined
  return answerRead({ groups: shown, rules: rules.map(describeOverrides), defaultId, watching })
}

export async function saveResolver(settings: ResolverSettings, id: string = crypto.randomUUID()) {
  await confirmWrite()
  checkResolver(settings, id)
  const saved = resolvers.find((resolver) => resolver.id === id)
  const next = { ...settings, id, tookMs: saved?.tookMs ?? 23 }
  resolvers = saved ? resolvers.map((other) => (other === saved ? next : other)) : [...resolvers, next]
  watch(`You ${saved ? 'changed' : 'added'} ${settings.name}.`)
}

export type FirstResolver = Omit<ResolverSettings, 'groupId'>

// getPublicResolvers returns the short list that setup offers.
export async function getPublicResolvers(): Promise<FirstResolver[]> {
  return answerRead([
    { name: 'Resolver A', address: 'dns.example.net', protocol: 'tls', bootstrap: '198.51.100.53' },
    { name: 'Resolver C', address: 'https://dns.example.org/dns-query', protocol: 'https', bootstrap: '198.51.100.54' },
  ])
}

// replaceResolvers makes this one the only resolver, during setup.
export async function replaceResolvers(resolver: FirstResolver) {
  await confirmWrite()
  const [{ id }] = resolvers
  const settings = { ...resolver, groupId: defaultId }
  checkResolver(settings, id)
  resolvers = [{ ...settings, id, tookMs: 9 }]
}

export async function deleteResolver(id: string) {
  await confirmWrite()
  watch(`You deleted ${resolvers.find((resolver) => resolver.id === id)!.name}.`)
  resolvers = resolvers.filter((resolver) => resolver.id !== id)
}

// testResolver asks a resolver that may not be saved. It returns how fast it answered, or nothing if it did not. In
// the example only 192.0.2.99 does not.
export async function testResolver(settings: ResolverAddress): Promise<{ tookMs?: number }> {
  await confirmWrite()
  refuse(checkAddress(settings))
  const isSilent = settings.address.trim() === '192.0.2.99' || exampleState === 'offline'
  return isSilent ? {} : { tookMs: 9 + (settings.address.length % 12) }
}

export async function addUpstreamGroup({ name, strategy }: GroupSettings) {
  await confirmWrite()
  checkGroupName(name)
  const id = crypto.randomUUID()
  groups = [...groups, { id, name, strategy }]
  return id
}

export async function updateUpstreamGroup(id: string, { name, strategy, resolverIds }: GroupSettings) {
  await confirmWrite()
  checkGroupName(name, id)
  groups = groups.map((group) => (group.id === id ? { id, name, strategy } : group))
  resolvers = resolvers.toSorted((one, other) => resolverIds.indexOf(one.id) - resolverIds.indexOf(other.id))
  watch(`You changed the group ${name}.`)
}

export async function deleteUpstreamGroup(id: string) {
  await confirmWrite()
  watch(`You deleted the group ${groups.find((group) => group.id === id)!.name}.`)
  groups = groups.filter((group) => group.id !== id)
  resolvers = resolvers.filter((resolver) => resolver.groupId !== id)
}

export async function setDefaultGroup(id: string) {
  await confirmWrite()
  defaultId = id
  watch('You changed the default group.')
}

export async function saveRule(typed: RuleSettings, id: string = crypto.randomUUID()) {
  await confirmWrite()
  const domain = typed.domain.toLowerCase()
  checkRule({ ...typed, domain }, id)
  const rule = { id, domain, clients: makeClientGroups(typed.clients), groupId: typed.groupId }
  const isNew = !rules.some((other) => other.id === id)
  rules = (isNew ? [...rules, rule] : rules.map((other) => (other.id === id ? rule : other))).toSorted(compareRules)
  watch(`You ${isNew ? 'added' : 'changed'} the rule ${nameSavedRule(rule)}.`)
}

export async function deleteRule(id: string) {
  await confirmWrite()
  watch(`You deleted the rule ${nameSavedRule(rules.find((rule) => rule.id === id)!)}.`)
  rules = rules.filter((rule) => rule.id !== id)
}

// chooseUpstream is what the server does for a query that nothing here answers.
export function chooseUpstream(name: string, client: ReturnType<typeof describeClient>) {
  const rule = rules.find(
    ({ domain, clients }) =>
      (!domain || isBelow(name, domain)) && (clients.length === 0 || clients.some((other) => isClient(other, client))),
  )
  const group = groups.find(({ id }) => id === (rule?.groupId ?? defaultId))!
  return {
    group: group.name,
    rule: rule && { id: rule.id, name: nameSavedRule(rule) },
    resolvers: resolvers.filter(({ groupId }) => groupId === group.id).map((resolver) => resolver.name),
  }
}

// findRulesFor returns the rules that name a client group.
export function findRulesFor(clientGroupId: string) {
  return rules
    .filter(({ clients }) => clients.some((client) => client.kind === 'group' && client.id === clientGroupId))
    .map((rule) => ({ id: rule.id, name: nameSavedRule(rule) }))
}

function watch(change: string) {
  watching = { until: Date.now() + 60_000, change }
}

function nameSavedRule(rule: RuleSettings) {
  return nameRule(rule, groups.find(({ id }) => id === rule.groupId)!.name)
}

// The longest domain first, and for the same domain those for some clients.
function compareRules(one: RuleSettings, other: RuleSettings) {
  const [labels, otherLabels] = [one, other].map(({ domain }) => domain.split('.').filter(Boolean).length)
  return otherLabels - labels || Number(other.clients.length > 0) - Number(one.clients.length > 0)
}

function describeOverrides(rule: (typeof rules)[number]): RoutingRule {
  const hidden = rules.filter(
    (other) =>
      rule.domain &&
      rule.clients.length === 0 &&
      other.clients.length > 0 &&
      other.domain !== rule.domain &&
      (!other.domain || isBelow(rule.domain, other.domain)) &&
      other.groupId !== rule.groupId,
  )
  const overrides = hidden.map((other) => ({
    clients: nameClients(other.clients),
    group: groups.find(({ id }) => id === other.groupId)!.name,
  }))
  return { ...rule, overrides }
}

function isBelow(name: string, domain: string) {
  return name === domain || name.endsWith(`.${domain}`)
}

function isClient(chosen: Client, client: ReturnType<typeof describeClient>) {
  if (chosen.kind === 'group') return client.groups.some(({ id }) => id === chosen.id)
  return chosen.kind === 'address' && isWithin(client.address, chosen.prefix)
}

// The new groups are made together with the rule.
function makeClientGroups(clients: Client[]) {
  return clients.map((client): Client => {
    if (client.kind !== 'new group') return client
    const id = client.name.toLowerCase().replaceAll(' ', '-')
    addExampleGroups({ [id]: client })
    return { kind: 'group', id, name: client.name }
  })
}

function checkResolver({ name, groupId, ...address }: ResolverSettings, id: string) {
  const fields = checkAddress(address)
  const isTaken = resolvers.some((other) => other.id !== id && other.name.toLowerCase() === name.toLowerCase())
  if (!name) fields.name = 'Give the resolver a name.'
  else if (isTaken) fields.name = `There is a resolver ${name} already.`
  if (!groups.some((group) => group.id === groupId)) fields.groupId = 'This group was deleted. Choose another.'
  const saved = resolvers.find((resolver) => resolver.id === id)
  if (saved && saved.groupId !== groupId && isNeeded(saved)) {
    fields.groupId = `It is the only resolver in ${groups.find((group) => group.id === saved.groupId)!.name}, ` +
      'which is in use. Add another resolver there first.'
  }
  refuse(fields)
}

// Without it, names that go to its group would not be answered.
function isNeeded({ id, groupId }: SavedResolver) {
  const isUsed = groupId === defaultId || rules.some((rule) => rule.groupId === groupId)
  return isUsed && !resolvers.some((other) => other.groupId === groupId && other.id !== id)
}

function checkAddress({ address, protocol, bootstrap }: ResolverAddress) {
  const fields: Record<string, string> = {}
  const isWeb = /^https:\/\/[^\s/]+/.test(address)
  const hostName = readHostName(address)
  if (!address) fields.address = 'Type the address of the resolver.'
  else if (protocol === 'https' && !isWeb) fields.address = 'Type an address that starts with https://.'
  else if (protocol !== 'https' && /[\s/]/.test(address)) fields.address = 'Type only an address or a host name.'
  else if (!hostName && !hasIPAddress(address)) {
    fields.address = 'Type an IP address such as 192.0.2.53, or a host name such as dns.example.com.'
  }
  if (hostName && !hasIPAddress(bootstrap)) fields.bootstrap = 'Type an IP address, such as 192.0.2.53.'
  return fields
}

function checkGroupName(name: string, id?: string) {
  const isTaken = groups.some((other) => other.id !== id && other.name.toLowerCase() === name.toLowerCase())
  if (!name) refuse({ name: 'Give the group a name.' })
  if (isTaken) refuse({ name: `There is a group ${name} already.` })
}

function checkRule({ domain, clients }: RuleSettings, id: string) {
  const isName = /^([a-z0-9_-]{1,63}\.)*[a-z0-9_-]{1,63}$/.test(domain) && domain.length <= 253
  if (domain && !isName) refuse({ domain: 'This is not a domain. Leave out https:// and everything after the name.' })
  if (!domain && clients.length === 0) {
    refuse({ clients: 'Choose clients or a domain. Where everything else goes is the last line of the list.' })
  }
  const nameKeys = (list: Client[]) => list.map((client) => getClientChip(client).id).toSorted().join()
  const same = rules.find(
    (rule) => rule.id !== id && rule.domain === domain && nameKeys(rule.clients) === nameKeys(clients),
  )
  if (same) refuse({ [domain ? 'domain' : 'clients']: `The rule ${nameSavedRule(same)} is about the same queries.` })
}

function refuse(fields: Record<string, string>) {
  if (Object.keys(fields).length === 0) return
  throw new ApiError('validation_failed', 'Not saved. Correct the marked fields.', fields)
}
