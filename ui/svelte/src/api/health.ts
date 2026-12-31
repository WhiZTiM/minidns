import { answerRead, confirmWrite, exampleState } from './api'
import { changeExampleCluster, getCluster } from './cluster'

// What minidns checks about itself on a node, as in "dns.self_query".
export interface Check {
  name: string
  text: string
  // The nodes where it has this result.
  nodes: string[]
  result: 'passing' | 'warn' | 'bad'
  since?: number
  advice?: { text: string; link?: { text: string; href: string } }
}

// For a minute after a change. If one of the checks starts to fail, the change is reverted.
export interface Watch {
  until: number
  change: { by: string; at: number; what: string }
  // What is put back if a check fails.
  old: string
  link: { text: string; href: string }
  checks: string[]
}

export interface RevertedChange {
  id: string
  text: string
  from: string
  to: string
  // A name or a value, and not words.
  isValue?: boolean
  by: string
  at: number
  // 'recent' was only reverted because it was made in the same minute.
  part: 'cause' | 'recent'
  // The form with the value that failed.
  editHref: string
  isAppliedAgain?: boolean
}

export interface SafeMode {
  node: string
  at: number
  // The check that failed, and why, as a sentence.
  check: string
  reason: string
  isFailing: boolean
  changes: RevertedChange[]
}

export interface Health {
  checks: Check[]
  watch?: Watch
  safeMode?: SafeMode
}

const minute = 60_000
const openedAt = Date.now()

const texts: Record<string, string> = {
  'dns.self_query': 'minidns answers its own test query',
  'dns.upstream.any': 'Every group of resolvers has one that answers',
  'dns.listening': 'minidns is listening for DNS queries',
  'store.integrity': 'The settings database is intact',
  'store.disk_space': 'There is enough free disk space',
  'sys.memory': 'Memory in use is under the limit',
  'cluster.primary_known': 'The nodes know which of them is the primary',
  'dns.snapshot.valid': 'The settings could be loaded',
  'dns.upstream.all': 'Every resolver answers',
  'dns.clients.refused': 'No client outside the home network asks',
  'blocklist.loaded': 'The blocklists are loaded',
  'blocklist.read': 'The blocklists can be read from the disk',
  'blocklist.fresh': 'The blocklists are up to date',
  'cluster.members': 'Every node can be reached',
  'cluster.eligible': 'Another node can become the primary',
  'cluster.conflicts': 'No change waits for a decision',
  'cluster.quarantined': 'Every node uses the newest settings',
  'cluster.converged': 'All nodes have the same settings',
  'cluster.versions': 'All nodes run the same version of minidns',
  'sys.clock': 'The clocks of the nodes agree',
}

const openUpstreams = { text: 'Open upstreams', href: '/upstreams' }
const openConflicts = { text: 'Open conflicts', href: '/cluster/conflicts' }

let safeMode: SafeMode | undefined = exampleState?.startsWith('safe-mode') || exampleState === 'two-banners'
  ? {
      node: 'pi-1',
      at: openedAt - 6 * minute,
      check: 'dns.upstream.any',
      reason: 'the only resolver left in the group Default did not answer pi-1',
      isFailing: exampleState === 'safe-mode-failing',
      changes: [
        {
          id: 'default',
          text: 'Resolvers of the group Default',
          from: 'Resolver A, Resolver B',
          to: 'New resolver',
          by: 'ada',
          at: openedAt - 6 * minute,
          part: 'cause',
          editHref: '/upstreams',
        },
        {
          id: 'cache',
          text: 'Memory for remembered answers',
          from: '64MB',
          to: '96MB',
          isValue: true,
          by: 'ada',
          at: openedAt - 7 * minute,
          part: 'recent',
          editHref: '/settings?edit=dns.cache.size&value=96MB',
        },
      ],
    }
  : undefined

export async function getHealth(): Promise<Health> {
  const { nodes, isOff } = await getCluster()
  const answering = nodes.filter((node) => node.silentMinutes === undefined).map((node) => node.name)
  const problems = await getExampleProblems(answering)
  const isAlone = isOff || nodes.length === 1
  const passing = Object.entries(texts)
    .filter(([name]) => !problems.some((problem) => problem.name === name))
    .filter(([name]) => !isAlone || !name.startsWith('cluster.'))
    .map(([name, text]): Check => ({ name, text, nodes: answering, result: 'passing' }))
  return answerRead({ checks: [...problems, ...passing], watch: getExampleWatch(), safeMode })
}

export async function leaveSafeMode() {
  await confirmWrite()
  safeMode = undefined
  changeExampleCluster({ safeMode: undefined })
}

export async function applyAgain(id: string) {
  await confirmWrite()
  if (!safeMode) return
  const changes = safeMode.changes.map((change) => (change.id === id ? { ...change, isAppliedAgain: true } : change))
  safeMode = { ...safeMode, changes }
}

function getExampleWatch(): Watch | undefined {
  const until = openedAt + 38_000
  if (exampleState !== 'watching' || Date.now() >= until) return undefined
  return {
    until,
    change: { by: 'ada', at: openedAt - 22_000, what: 'the address of Resolver B' },
    old: 'the old address',
    link: openUpstreams,
    checks: ['dns.self_query', 'dns.upstream.any', 'dns.snapshot.valid'],
  }
}

function linkToNode(name: string) {
  return { text: `Open ${name}`, href: `/cluster/nodes/${encodeURIComponent(name)}` }
}

async function getExampleProblems(answering: string[]): Promise<Check[]> {
  const { nodes, conflicts, fullDisk } = await getCluster()
  const problems: Check[] = []
  const setBack = nodes.find((node) => node.setBack)
  if (safeMode?.isFailing) {
    problems.push(
      {
        name: 'dns.upstream.any',
        text: 'No resolver in the group Default answers',
        nodes: ['pi-1'],
        result: 'bad',
        since: safeMode.at,
        advice: { text: 'Check the internet connection of pi-1.', link: openUpstreams },
      },
      {
        name: 'dns.self_query',
        text: 'minidns does not answer its own test query',
        nodes: ['pi-1'],
        result: 'bad',
        since: safeMode.at,
        advice: { text: 'It should pass again when a resolver answers.' },
      },
    )
  }
  if (conflicts) {
    problems.push({
      name: 'cluster.conflicts',
      text: `${conflicts.length} items were changed on two nodes`,
      nodes: answering,
      result: 'warn',
      since: openedAt - 20 * minute,
      advice: { text: 'Choose which version to keep.', link: openConflicts },
    })
  }
  if (setBack) {
    problems.push({
      name: 'cluster.quarantined',
      text: `${setBack.name} uses its last working settings`,
      nodes: [setBack.name],
      result: 'warn',
      since: setBack.setBack!.at,
      advice: { text: 'A change stopped DNS there.', link: linkToNode(setBack.name) },
    })
  }
  if (fullDisk) {
    problems.push({
      name: 'store.disk_space',
      text: `The disk on ${fullDisk.node} is full`,
      nodes: [fullDisk.node],
      result: 'bad',
      since: openedAt - 8 * minute,
      advice: { text: `Make ${fullDisk.neededMB} MB free. DNS goes on, but nothing can be saved.` },
    })
  }
  const silent = nodes.find((node) => node.silentMinutes !== undefined)
  if (silent) {
    problems.push(
      {
        name: 'cluster.members',
        text: `${silent.name} cannot be reached`,
        nodes: answering,
        result: 'bad',
        since: openedAt - silent.silentMinutes! * minute,
        advice: {
          text: `Check that ${silent.name} has power and is on the network.`,
          link: linkToNode(silent.name),
        },
      },
      {
        name: 'dns.upstream.all',
        text: 'pi-2 cannot reach Resolver B',
        nodes: ['pi-2'],
        result: 'warn',
        since: openedAt - 6 * minute,
        advice: { text: 'pi-2 asks Resolver A meanwhile.', link: openUpstreams },
      },
      {
        name: 'blocklist.fresh',
        text: 'The list Trackers is out of date',
        nodes: answering,
        result: 'warn',
        since: openedAt - 9 * 24 * 60 * minute,
        advice: { text: 'It could not be fetched.', link: { text: 'Open blocklists', href: '/blocklists' } },
      },
    )
  }
  return problems
}
