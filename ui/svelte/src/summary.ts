import type { Blocklist } from './api/blocklists'
import type { Cluster } from './api/cluster'
import { formatMinutes, formatNames, formatTime } from './format'
import type { MarkKind } from './ui/Mark.svelte'

export interface Summary {
  mark: MarkKind
  verdict: string
  sentence: string
  status: string
  shortStatus: string // For the top bar of a phone.
}

const healthy = { mark: 'ok', status: 'Healthy', shortStatus: 'Healthy' } as const

// getSummary says how the nodes are doing. The most serious state comes first.
export function getSummary(cluster: Cluster): Summary {
  const { safeMode, conflicts, fullDisk } = cluster
  if (cluster.isLost) {
    return {
      mark: 'bad',
      verdict: `${cluster.servedBy} does not answer.`,
      sentence: 'This page shows what it said last.',
      status: `No contact with ${cluster.servedBy}`,
      shortStatus: 'No contact',
    }
  }
  if (safeMode) {
    const status = { mark: 'bad', status: `Safe mode on ${safeMode.node}`, shortStatus: 'Safe mode' } as const
    if (safeMode.isFailing) {
      return {
        ...status,
        verdict: 'Safe mode: DNS is still failing.',
        sentence: `${safeMode.node} answers only the names it still remembers.`,
      }
    }
    return {
      ...status,
      verdict: `DNS is working again. ${formatChanges(safeMode.changeCount)} reverted.`,
      sentence: `DNS had stopped on ${safeMode.node}. Only root can make changes until root leaves safe mode.`,
    }
  }
  if (conflicts) {
    const items = conflicts.length === 1 ? '1 item' : `${conflicts.length} items`
    return {
      mark: 'warn',
      verdict: 'DNS is answering. A choice is waiting.',
      sentence: `Two nodes changed ${items} while they were disconnected. Root chooses which version is kept.`,
      status: `Conflicts: ${items}`,
      shortStatus: 'Conflicts',
    }
  }
  const setBack = cluster.nodes.find((node) => node.setBack)
  if (setBack) {
    return {
      mark: 'warn',
      verdict: `DNS is answering. ${setBack.name} was set back.`,
      sentence: `A change stopped DNS on ${setBack.name}, so it uses the settings from before.`,
      status: `Degraded: ${setBack.name} set back`,
      shortStatus: 'Degraded',
    }
  }
  if (!cluster.primary) {
    return {
      mark: 'warn',
      verdict: 'DNS is answering. The cluster is choosing a primary.',
      sentence: 'Changes can be saved again in a few seconds.',
      status: 'Choosing a primary',
      shortStatus: 'No primary',
    }
  }
  if (fullDisk) {
    return {
      mark: 'warn',
      verdict: `DNS is answering. The disk on ${fullDisk.node} is full.`,
      sentence: `Changes can be saved again when there is ${fullDisk.neededMB} MB free.`,
      status: `Disk full on ${fullDisk.node}`,
      shortStatus: 'Disk full',
    }
  }
  const silent = cluster.nodes.filter((node) => node.silentMinutes !== undefined)
  if (silent.length > 0) {
    const answering = cluster.nodes.filter((node) => !silent.includes(node))
    const names = formatNames(silent.map((node) => node.name))
    const minutes = formatMinutes(silent[0].silentMinutes!)
    const others = formatNames(answering.map((node) => node.name))
    return {
      mark: 'warn',
      verdict: 'DNS is answering. One node is not.',
      sentence: `${others} are answering queries. ${names} has not answered for ${minutes}.`,
      status: `Degraded: ${names} unreachable`,
      shortStatus: 'Degraded',
    }
  }
  const nodes = cluster.nodes.length > 1 ? `All ${cluster.nodes.length} nodes are answering.` : 'The node is answering.'
  return { ...healthy, verdict: 'DNS is working.', sentence: nodes }
}

export interface Status {
  mark: MarkKind
  text: string
  shortText: string // For the top bar of a phone.
  // Problems beside the one that the text names.
  otherCount: number
}

// getStatus is what the top bar says: the most serious problem, and how many others there are.
export function getStatus(cluster: Cluster, pause: { until: number | null } | null, brokenLists: Blocklist[]): Status {
  const summary = getSummary(cluster)
  const node = { mark: summary.mark, text: summary.status, shortText: summary.shortStatus }
  const problems = summary.mark === 'ok' ? [] : [node]
  if (pause) {
    const text = pause.until ? `Blocking paused until ${formatTime(pause.until)}` : 'Blocking paused'
    problems.push({ mark: 'warn', text, shortText: 'Paused' })
  }
  for (const list of brokenLists) {
    problems.push({ mark: 'warn', text: describeBrokenList(list), shortText: 'Old list' })
  }
  return { ...(problems[0] ?? node), otherCount: Math.max(0, problems.length - 1) }
}

function describeBrokenList({ name, updatedAt }: Blocklist) {
  if (!updatedAt) return `${name} list could not be fetched`
  const days = Math.floor((Date.now() - updatedAt) / (24 * 60 * 60_000))
  if (days === 0) return `${name} list was not updated`
  return `${name} list is ${days === 1 ? '1 day' : `${days} days`} old`
}

// "1 change was", "2 changes were"
export function formatChanges(count: number) {
  return count === 1 ? '1 change was' : `${count} changes were`
}

// describeServer says which node shows the page. A single node needs no name.
export function describeServer({ nodes, servedBy, primary, version }: Cluster): string[] {
  const lines = [`Version ${version}`]
  if (nodes.length === 1) return lines
  const isPrimary = servedBy === primary
  if (!isPrimary) lines.unshift(primary ? `The primary is ${primary}.` : 'There is no primary now.')
  return [`Served by ${servedBy}, ${isPrimary ? 'the primary' : 'a standby'}.`, ...lines]
}
