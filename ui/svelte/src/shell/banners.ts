import type { Cluster } from '../api/cluster'
import type { Role } from '../api/session'
import { formatChanges } from '../summary'

export interface Banner {
  // Red is for what stops DNS or changes for everyone.
  kind: 'bad' | 'warn'
  // A screen reader is interrupted to say it.
  isUrgent?: boolean
  text: string
  // Who can act on it.
  role?: Role
  action?: { text: string; href: string }
}

// getBanners lists what holds now, the most urgent first.
export function getBanners(cluster: Cluster): Banner[] {
  const { safeMode, conflictCount, keptRoot, fullDisk } = cluster
  const setBack = cluster.nodes.find((node) => node.setBack)
  const banners: (Banner | false | undefined | 0 | '')[] = [
    cluster.isLost && { kind: 'bad', isUrgent: true, text: `Lost contact with ${cluster.servedBy}. Retrying.` },
    safeMode && {
      kind: 'bad',
      isUrgent: true,
      text:
        `${formatChanges(safeMode.changeCount)} reverted because DNS stopped working on ${safeMode.node}. ` +
        'Only root can make changes.',
      role: 'root',
      action: { text: 'Review', href: '/cluster/health' },
    },
    conflictCount && {
      kind: 'warn',
      text:
        'Two nodes changed the same items while disconnected. ' +
        'These items cannot be changed until you choose which to keep.',
      role: 'root',
      action: { text: 'Resolve', href: '/cluster/conflicts' },
    },
    setBack && {
      kind: 'warn',
      text: `${setBack.name} is using its last working configuration, because a change stopped DNS there.`,
      role: 'root',
      action: { text: 'Review', href: '/cluster' },
    },
    keptRoot && {
      kind: 'warn',
      text: `${keptRoot} was kept as root, because a merge left no root user.`,
      role: 'root',
      action: { text: 'Confirm or change', href: '/settings/users' },
    },
    !cluster.primary && {
      kind: 'warn',
      text: 'The cluster is choosing a primary. Changes can be saved again in a few seconds.',
    },
    fullDisk && {
      kind: 'warn',
      text:
        `The disk on ${fullDisk.node} is full. ` +
        `Changes can be saved again when there is ${fullDisk.neededMB} MB free.`,
      action: { text: 'Open health', href: '/cluster/health' },
    },
    cluster.isOutOfDate && {
      kind: 'warn',
      text: `Showing data from ${cluster.servedBy}, which may be out of date.`,
    },
  ]
  return banners.filter((banner) => !!banner)
}
