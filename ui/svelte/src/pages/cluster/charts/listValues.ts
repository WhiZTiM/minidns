import type { Measurements, NodeMeasurements, Values } from '../../../api/measurements'
import { formatDegrees, formatGB, formatMB, formatMilliseconds, formatShare } from './units'
import type { ValueColumn } from './ValueTable.svelte'

// What the charts of a node show, for ValueTable.
export function listNodeValues(node: NodeMeasurements): ValueColumn[] {
  return [
    { title: 'CPU, average', texts: write(node.cpu, formatShare) },
    { title: 'CPU, highest', texts: write(node.cpuHighest, formatShare) },
    { title: 'Memory of minidns', texts: write(node.memoryMB, formatMB) },
    { title: 'Free disk space', texts: write(node.freeDiskGB, formatGB) },
    { title: 'Written to disk', texts: write(node.writtenMB, formatMB) },
    ...(node.temperature ? [{ title: 'Temperature', texts: write(node.temperature, formatDegrees) }] : []),
    { title: 'Slow answers', texts: write(node.slowAnswerMs, formatMilliseconds) },
  ]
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
