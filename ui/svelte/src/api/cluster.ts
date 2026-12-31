import { readPrefix } from '../dns/addresses'
import { answerRead, ApiError, confirmWrite, exampleState } from './api'
import { resetExampleSetting } from './settings'

export interface ClusterNode {
  name: string
  address: string
  role: 'Primary' | 'Standby'
  version: string
  // Of the nodes that are able, the one with the highest weight is the primary.
  weight: number
  term: number
  settingsHash: string
  // Left out if it answers.
  silentMinutes?: number
  // The change that stopped DNS on it. It answers with the settings from before.
  setBack?: { by: string; at: number; key: string; setting: string; from: string; to: string }
  // Another cluster may add it until then.
  joinableUntil?: number
}

// What two nodes changed while they were disconnected. It cannot be changed until root has chosen a side.
export interface Conflict {
  kind: 'name' | 'setting'
  // The full name, or the key of the setting.
  id: string
}

export interface Cluster {
  nodes: ClusterNode[]
  // The node that shows the UI.
  servedBy: string
  // Left out while the cluster is choosing one.
  primary?: string
  version: string
  // The node has no cluster key.
  isOff?: boolean
  // What a banner says on every page.
  safeMode?: { node: string; changeCount: number; isFailing: boolean }
  conflicts?: Conflict[]
  keptRoot?: string
  fullDisk?: { node: string; neededMB: number }
  isOutOfDate?: boolean
  // Set by Shell while the node that shows the UI does not answer.
  isLost?: boolean
}

export type JoinFailure =
  | 'unreachable'
  | 'self'
  | 'auth'
  | 'version'
  | 'not_joinable'
  | 'wrong_cluster'
  | 'full'
  | 'busy'

export interface Join {
  address: string
  weight: number
  // The place of the step that is running, of the five on the page. 5 when all are done.
  step: number
  copied: number
  total: number
  failure?: JoinFailure
}

const minute = 60_000
const openedAt = Date.now()
const common = { role: 'Standby' as const, version: '0.3.0', term: 14, settingsHash: 'a41f09c2' }
const pi1: ClusterNode = { ...common, name: 'pi-1', address: '192.0.2.1', role: 'Primary', weight: 200 }
const pi2: ClusterNode = { ...common, name: 'pi-2', address: '192.0.2.2', weight: 100 }
const nas1: ClusterNode = { ...common, name: 'nas-1', address: '192.0.2.4', weight: 50 }

const cluster: Cluster = { servedBy: 'pi-2', version: '0.3.0', primary: 'pi-1', nodes: [pi1, pi2, nas1] }
const joinFailures: Record<JoinFailure, number> = {
  unreachable: 0,
  self: 0,
  auth: 1,
  version: 1,
  wrong_cluster: 2,
  full: 2,
  not_joinable: 2,
  busy: 2,
}
let join: { address: string; weight: number; startedAt: number } | undefined

const exampleConflicts: Conflict[] = [
  { kind: 'name', id: 'nas.home.example.com' },
  { kind: 'setting', id: 'dns.block.response' },
]

switch (exampleState) {
  // Clustering is on, but there is one node.
  case 'fresh':
    Object.assign(cluster, { nodes: [{ ...pi2, role: 'Primary' }], primary: 'pi-2' })
    break
  case 'off':
    Object.assign(cluster, { nodes: [{ ...pi2, role: 'Primary' }], primary: 'pi-2', isOff: true })
    break
  case 'fine':
  case 'watching':
    break
  case 'quarantined': {
    const change = { key: 'sys.memory.limit', setting: 'the memory limit for minidns', from: '256MB', to: '64MB' }
    pi2.setBack = { by: 'ada', at: openedAt - 12 * minute, ...change }
    break
  }
  case 'safe-mode':
  case 'safe-mode-failing':
    cluster.safeMode = { node: 'pi-1', changeCount: 2, isFailing: exampleState === 'safe-mode-failing' }
    break
  case 'conflicts':
    cluster.conflicts = exampleConflicts
    break
  case 'two-banners':
    cluster.safeMode = { node: 'pi-1', changeCount: 2, isFailing: false }
    cluster.conflicts = exampleConflicts
    break
  case 'kept-root':
    cluster.keptRoot = 'sam'
    break
  case 'disk-full':
    cluster.fullDisk = { node: 'pi-1', neededMB: 50 }
    break
  case 'out-of-date':
    cluster.isOutOfDate = true
    break
  default:
    Object.assign(nas1, { silentMinutes: 4, version: '0.2.9', term: 12, settingsHash: '9c07e2b1' })
    if (exampleState === 'no-primary') cluster.primary = undefined
}

export function isInConflict({ conflicts = [] }: Cluster, kind: Conflict['kind'], id: string) {
  return conflicts.some((conflict) => conflict.kind === kind && conflict.id === id)
}

// The frame of the page is also there while the page itself loads or fails.
export async function getCluster(): Promise<Cluster> {
  if (exampleState === 'lost' && Date.now() > openedAt + 1000) {
    throw new ApiError('node_unreachable', 'pi-2 does not answer.')
  }
  return structuredClone(cluster)
}

export async function removeNode(name: string) {
  await confirmWrite()
  cluster.nodes = cluster.nodes.filter((node) => node.name !== name)
  if (name === cluster.primary) choosePrimary()
}

// preferNode gives a node the highest weight. The others keep their order.
export async function preferNode(name: string) {
  const others = getByWeight(cluster.nodes).filter((node) => node.name !== name)
  const weights = getByWeight(cluster.nodes).map(({ weight }) => weight)
  await saveWeights(Object.fromEntries([name, ...others.map((node) => node.name)].map((key, i) => [key, weights[i]])))
}

export async function saveWeights(weights: Record<string, number>) {
  await confirmWrite()
  for (const node of cluster.nodes) node.weight = weights[node.name]
  choosePrimary()
}

export async function allowJoining(name: string) {
  await changeNode(name, { joinableUntil: Date.now() + 10 * minute })
}

export async function stopJoining(name: string) {
  await changeNode(name, { joinableUntil: undefined })
}

// revertChange puts back, on all nodes, the setting that stopped DNS on one of them.
export async function revertChange(name: string) {
  const { setBack } = cluster.nodes.find((node) => node.name === name)!
  await changeNode(name, { setBack: undefined })
  if (setBack) resetExampleSetting(setBack.key)
}

export async function confirmKeptRoot() {
  await confirmWrite()
  cluster.keptRoot = undefined
}

export async function addNode(address: string, weight: number) {
  await confirmWrite()
  if (readPrefix(address)?.addressCount !== 1n) {
    throw new ApiError('validation_failed', 'Not added.', { address: 'Type an address such as 192.0.2.5.' })
  }
  join = { address, weight, startedAt: Date.now() }
}

// getJoin tells how far the adding of a node is, or how the last one ended. Null after clearJoin.
export async function getJoin(): Promise<Join | null> {
  if (!join) return answerRead(null)
  const { address, weight, startedAt } = join
  const total = 3870
  const { step, copied } = getExampleProgress((Date.now() - startedAt) / 1000, total)
  const failure = (Object.keys(joinFailures) as JoinFailure[]).find((reason) => reason === exampleState)
  if (failure && step >= joinFailures[failure]) {
    return answerRead({ address, weight, step: joinFailures[failure], copied: 0, total, failure })
  }
  if (step === 5 && !cluster.nodes.some((node) => node.address === address)) {
    cluster.nodes.push({ ...common, name: `pi-${cluster.nodes.length + 1}`, address, weight })
  }
  return answerRead({ address, weight, step, copied, total })
}

export function clearJoin() {
  join = undefined
}

export function getByWeight(nodes: ClusterNode[]) {
  return nodes.toSorted((one, other) => other.weight - one.weight)
}

export function canBePrimary(node: ClusterNode) {
  return node.silentMinutes === undefined && !node.setBack
}

// For the example data of the other files.
export function changeExampleCluster(changes: Partial<Cluster>) {
  Object.assign(cluster, changes)
}

function getExampleProgress(seconds: number, total: number) {
  if (seconds < 1.5) return { step: Math.floor(seconds * 2), copied: 0 }
  const copied = Math.min(total, Math.floor((seconds - 1.5) * 1204))
  if (copied < total) return { step: 3, copied }
  return { step: seconds < 6 ? 4 : 5, copied }
}

function choosePrimary() {
  const next = getByWeight(cluster.nodes).find(canBePrimary)?.name
  if (!next || next === cluster.primary) return
  cluster.primary = undefined
  setTimeout(() => setExamplePrimary(next), 6000)
}

async function changeNode(name: string, changes: Partial<ClusterNode>) {
  await confirmWrite()
  Object.assign(cluster.nodes.find((node) => node.name === name)!, changes)
}

function setExamplePrimary(name: string) {
  cluster.primary = name
  for (const node of cluster.nodes) node.role = node.name === name ? 'Primary' : 'Standby'
}
