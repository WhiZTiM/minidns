<!-- The nodes beside each other, and how changes reach them. -->
<script lang="ts">
  import type { ClusterNode } from '../../../api/cluster'
  import type { Measurements, NodeMeasurements } from '../../../api/measurements'
  import { formatMinutes, formatNames } from '../../../format'
  import { getFrame } from '../../../frame'
  import { withQuery } from '../../../routing.svelte'
  import Section from '../../../ui/Section.svelte'
  import Status from '../../../ui/Status.svelte'
  import Table, { type Column } from '../../../ui/Table.svelte'
  import Verdict from '../../../ui/Verdict.svelte'
  import Swatch from '../../dashboard/Swatch.svelte'
  import { Reading } from './reading.svelte'
  import RowChart, { type ChartRow } from './RowChart.svelte'
  import { stepNames } from './times'
  import Trend from './Trend.svelte'
  import { formatDegrees, formatGB, formatMB, formatMilliseconds, formatShare } from './units'
  import WhatHappened from './WhatHappened.svelte'

  let { measurements }: { measurements: Measurements } = $props()

  const frame = getFrame()
  const reading = new Reading()

  const nodes = $derived(frame.cluster.nodes)
  const silent = $derived(nodes.filter((node) => node.silentMinutes !== undefined))
  const upToDate = $derived(
    Object.entries(measurements.missingChanges).flatMap(([name, counts]) => (counts.at(-1) === 0 ? [name] : [])),
  )
  const delay = $derived(`usually ${measurements.usualDelayMs} ms after it is made`)
  const states: ChartRow[] = $derived(
    Object.entries(measurements.states).map(([name, values]) => ({
      title: name,
      names: [name],
      kind: 'states',
      values,
    })),
  )
  const changes: ChartRow[] = $derived([
    { title: 'Made', names: [], kind: 'bars', values: measurements.changes, format: formatMade },
    ...Object.entries(measurements.missingChanges).map(([name, values]) => ({
      title: `Missing on ${name}`,
      names: [name],
      kind: 'bars' as const,
      values,
      format: (count: number | null) => (count ? `${count} behind` : 'Has all'),
    })),
  ])
  const links: ChartRow[] = $derived(
    measurements.links.map(({ from, to, ms }) => ({
      title: `${from} to ${to}`,
      names: [from, to],
      kind: 'line',
      values: ms,
      format: (time: number | null) => (time === null ? 'No answer' : formatMilliseconds(time)),
    })),
  )
  const columns: Column<ClusterNode>[] = [
    { title: 'Node', kind: 'name', text: ({ name }) => name, phone: 'title' },
    { title: 'CPU', cell: cpu, phone: 'title-end' },
    { title: 'Memory', cell: memory, phone: 'second' },
    { title: 'Free disk space', cell: disk, phone: 'second-end' },
    { title: 'Temperature', cell: temperature, phone: 'more' },
  ]

  function formatMade(count: number | null) {
    return count === 1 ? '1 change' : `${count} changes`
  }

  function getBehind({ name }: ClusterNode) {
    const count = measurements.missingChanges[name]?.at(-1) ?? 0
    return count === 0 ? 'is not answering' : `is ${formatMade(count)} behind`
  }

  function getMeasured({ name }: ClusterNode): NodeMeasurements | undefined {
    return measurements.nodes[name]
  }
</script>

{#snippet cpu(row: ClusterNode)}
  {const node = $derived(getMeasured(row))}
  {#if node}<Trend text={formatShare(node.now.cpu)} values={node.cpu} to={12} />
  {:else}<Status kind="bad">No answer</Status>{/if}
{/snippet}
{#snippet memory(row: ClusterNode)}
  {const node = $derived(getMeasured(row))}
  {#if node}<Trend text={formatMB(node.now.memoryMB)} values={node.memoryMB} to={measurements.memoryLimitMB} />{/if}
{/snippet}
{#snippet disk(row: ClusterNode)}
  {const node = $derived(getMeasured(row))}
  {#if node}<Trend text={formatGB(node.now.freeDiskGB)} values={node.freeDiskGB} to={32} />{/if}
{/snippet}
{#snippet temperature(row: ClusterNode)}
  {const node = $derived(getMeasured(row))}
  {#if node?.temperature && node.now.temperature !== undefined}
    <Trend text={formatDegrees(node.now.temperature)} values={node.temperature} from={30} to={80} />
  {:else if node}<span class="caption">Not known</span>{/if}
{/snippet}

{#if silent.length > 0}
  <Verdict kind="warn" title={silent.map((node) => `${node.name} ${getBehind(node)}.`).join(' ')}>
    {#each silent as { name, silentMinutes } (name)}
      {silent.length > 1 ? name : 'It'} has not answered for {formatMinutes(silentMinutes!)}, and gets what it missed when
      it is back.{' '}
    {/each}
    {#if upToDate.length > 0}{formatNames(upToDate)} {upToDate.length > 1 ? 'have' : 'has'} every change, {delay}.{/if}
  </Verdict>
{:else}
  <Verdict kind="ok" title="Every node has every change.">A change reaches them {delay}.</Verdict>
{/if}
<Section title="Nodes">
  <div class="lines">
    <p class="small secondary">How much each machine has to do now, and how that changed.</p>
    <Table
      label="Nodes"
      rows={nodes}
      {columns}
      getKey={({ name }) => name}
      detailHref={({ name }) => withQuery('/cluster/charts', { node: name })}
    />
  </div>
</Section>
<Section title="Who was primary">
  <div class="lines">
    <p class="key small secondary">
      <span><Swatch color="var(--bar-cache)" />Primary</span>
      <span><Swatch color="var(--line)" />Standby</span>
      <span class="silent"><Swatch color="var(--danger-tint)" />No answer</span>
    </p>
    <RowChart title="Node" rows={states} {measurements} {reading} />
  </div>
</Section>
<Section title="Changes">
  <div class="lines">
    <p class="small secondary">
      What was changed in the configuration, and how many changes a node still had to receive.
    </p>
    <RowChart title="Per {stepNames[measurements.period]}" rows={changes} least={3} {measurements} {reading} />
  </div>
</Section>
<Section title="Time between the nodes">
  <div class="lines">
    <p class="small secondary">How long a message takes there and back.</p>
    <RowChart title="Between" rows={links} {measurements} {reading} />
  </div>
</Section>
{#if measurements.events.length > 0}
  <WhatHappened events={measurements.events} {measurements} {reading} />
{/if}

<style>
  .key {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 16px;
  }

  .key span {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .silent :global(i) {
    outline: 1px solid var(--danger-line);
  }
</style>
