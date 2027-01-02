import type { Measurements, Values } from '../../../api/measurements'
import { formatDegrees, formatGB, formatMB, formatMilliseconds, formatShare } from './units'
import type { ValueColumn } from './ValueTable.svelte'

// What the charts of the nodes show, for ValueTable.
export function listNodeValues({ nodes, dns }: Measurements, names: string[]): ValueColumn[] {
  return names.flatMap((name) => {
    const node = nodes[name]
    if (!node) return []
    const { usualMs, slowMs, queries, failed } = dns[name]
    return [
      { title: `${name}: answer time`, texts: write(usualMs, formatMilliseconds) },
      { title: `${name}: slow answers`, texts: write(slowMs, formatMilliseconds) },
      { title: `${name}: queries`, texts: write(queries, String) },
      { title: `${name}: failed answers`, texts: write(failed, String) },
      { title: `${name}: CPU`, texts: write(node.cpu, formatShare) },
      ...(node.temperature ? [{ title: `${name}: temperature`, texts: write(node.temperature, formatDegrees) }] : []),
      { title: `${name}: memory`, texts: write(node.memoryMB, formatMB) },
      { title: `${name}: free disk space`, texts: write(node.freeDiskGB, formatGB) },
    ]
  })
}

// What the charts of the cluster show, for ValueTable.
export function listClusterValues({ states, changes, missingChanges, links }: Measurements): ValueColumn[] {
  return [
    ...Object.entries(states).map(([name, texts]) => ({ title: name, texts })),
    { title: 'Changes', texts: changes.map(String) },
    ...Object.entries(missingChanges).map(([name, counts]) => ({ title: `Missing on ${name}`, texts: counts.map(String) })),
    ...links.map(({ from, to, ms }) => ({ title: `${from} to ${to}`, texts: write(ms, formatMilliseconds) })),
  ]
}

function write(values: Values, format: (value: number) => string) {
  return values.map((value) => (value === null ? 'No data' : format(value)))
}
