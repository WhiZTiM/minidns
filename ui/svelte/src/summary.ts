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

// getSummary says how DNS is doing. The most serious state comes first.
export function getSummary(cluster: Cluster, pause: { until: number | null } | null, now: number): Summary {
  const { safeMode, conflictCount, fullDisk } = cluster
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
  if (conflictCount) {
    const items = conflictCount === 1 ? '1 item' : `${conflictCount} items`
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
  if (pause) {
    const end = pause.until
      ? `until ${formatTime(pause.until)}, ${formatMinutes(Math.ceil((pause.until - now) / 60_000))} from now`
      : 'until someone resumes it'
    return {
      mark: 'warn',
      verdict: 'DNS is answering. Blocking is paused.',
      sentence: `Nothing is blocked ${end}. Paused by ada.`,
      status: 'Blocking paused',
      shortStatus: 'Paused',
    }
  }
  const nodes = cluster.nodes.length > 1 ? `All ${cluster.nodes.length} nodes are answering.` : 'The node is answering.'
  return { ...healthy, verdict: 'DNS is working.', sentence: `${nodes} Nothing needs attention.` }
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
