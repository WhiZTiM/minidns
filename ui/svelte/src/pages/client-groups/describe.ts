import type { ClientGroup, GroupUse, Overlap } from '../../api/clientGroups'
import { formatNames } from '../../format'

// summarizeUses counts what uses a group: "2 local names, 1 blocklist".
export function summarizeUses(uses: GroupUse[]): string {
  const count = (kind: GroupUse['kind']) => new Set(uses.filter((use) => use.kind === kind).map(({ name }) => name)).size
  return [
    describeCount(count('local name'), 'local name'),
    describeCount(count('blocklist'), 'blocklist'),
    describeCount(count('name by hand'), 'allowed or blocked name'),
    describeCount(count('routing rule'), 'routing rule'),
  ]
    .filter(Boolean)
    .join(', ')
}

function describeCount(count: number, noun: string) {
  return count > 0 && `${count} ${noun}${count === 1 ? '' : 's'}`
}

interface UseLink {
  title: string
  isName: boolean
  href: string
  // After the name.
  detail: string
}

export function describeUse(use: GroupUse, group: string): UseLink {
  if (use.kind === 'local name') {
    const href = `/local-dns/${use.zone}/names/${use.name}`
    return { title: 'Local name', isName: true, href, detail: `, answer ${use.answer}` }
  }
  if (use.kind === 'blocklist') {
    const detail = `, applies ${use.appliesTo === 'only' ? 'only to' : 'to everyone except'} ${group}`
    return { title: 'Blocklist', isName: false, href: `/blocklists/${use.id}`, detail }
  }
  if (use.kind === 'name by hand') {
    const isAllowed = use.action === 'allow'
    const path = isAllowed ? '/allowed-names' : '/allowed-names/blocked'
    const href = `${path}?search=${encodeURIComponent(use.name)}`
    return { title: isAllowed ? 'Allowed name' : 'Blocked name', isName: true, href, detail: '' }
  }
  return { title: 'Routing rule', isName: false, href: `/upstreams/rules/${use.id}`, detail: '' }
}

// groupOverlaps brings those with the same other group together.
export function groupOverlaps(overlaps: Overlap[]) {
  const others = new Map(overlaps.map(({ group }) => [group.id, group]))
  return [...others.values()].map((group) => ({
    group,
    prefixes: overlaps.filter((overlap) => overlap.group.id === group.id).map(({ prefix }) => prefix),
  }))
}

// describeOverlaps is for the table, where the addresses stand above it.
export function describeOverlaps({ overlaps, prefixes: all }: ClientGroup): string[] {
  return groupOverlaps(overlaps).map(({ group, prefixes }) => {
    if (all.length === 1) return `Also in ${group.name}`
    if (prefixes.length < all.length) return `${formatNames(prefixes)}: also in ${group.name}`
    return `${all.length === 2 ? 'Both' : 'All'} are also in ${group.name}`
  })
}
