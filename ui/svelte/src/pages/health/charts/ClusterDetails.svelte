<!-- How the nodes work together, and how changes reach them. -->
<script lang="ts">
  import type { Measurements } from '../../../api/measurements'
  import Section from '../../../ui/Section.svelte'
  import Swatch from '../../dashboard/Swatch.svelte'
  import { Reading } from './reading.svelte'
  import RowChart, { type ChartRow } from './RowChart.svelte'
  import { stepNames } from './times'
  import { formatMilliseconds } from './units'

  let { measurements }: { measurements: Measurements } = $props()

  const reading = new Reading()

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

  function formatMade(count: number | null) {
    return count === 1 ? '1 change' : `${count} changes`
  }
</script>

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
      What was changed in the configuration, and how many changes a node still had to receive. One usually
      arrives {measurements.usualDelayMs} ms after it is made.
    </p>
    <RowChart title="Per {stepNames[measurements.period]}" rows={changes} least={3} hasOwnScales isTall {measurements} {reading} />
  </div>
</Section>
<Section title="Time between the nodes">
  <div class="lines">
    <p class="small secondary">How long a message takes there and back.</p>
    <RowChart title="Between" rows={links} isTall {measurements} {reading} />
  </div>
</Section>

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
