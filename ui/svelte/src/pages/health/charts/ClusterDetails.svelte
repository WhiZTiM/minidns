<!-- How the nodes work together, and how changes reach them. -->
<script lang="ts">
  import type { Measurements } from '../../../api/measurements'
  import Section from '../../../ui/Section.svelte'
  import Swatch from '../../dashboard/Swatch.svelte'
  import { getSeriesColor } from './draw'
  import LineChart, { type Series } from './LineChart.svelte'
  import { Reading } from './reading.svelte'
  import StateChart from './StateChart.svelte'
  import { stepNames } from './times'
  import { formatMilliseconds } from './units'

  let { measurements }: { measurements: Measurements } = $props()

  const reading = new Reading()

  const names = $derived(Object.keys(measurements.states))
  const changes: Series[] = $derived([
    { name: 'Made', color: 'var(--text)', values: measurements.changes },
    ...Object.entries(measurements.missingChanges).map(([name, values]) => ({
      name: `Missing on ${name}`,
      color: getSeriesColor(names.indexOf(name)),
      values,
    })),
  ])
  const links: Series[] = $derived(
    measurements.links.map(({ from, to, ms }, place) => ({
      name: `${from} to ${to}`,
      color: getSeriesColor(place),
      values: ms,
      missing: 'No answer',
    })),
  )
</script>

<Section title="Who was primary">
  <div class="lines">
    <p class="key small secondary">
      <span><Swatch color="var(--bar-cache)" />Primary</span>
      <span><Swatch color="var(--line)" />Standby</span>
      <span class="silent"><Swatch color="var(--danger-tint)" />No answer</span>
    </p>
    <StateChart title="Node" states={measurements.states} {measurements} {reading} />
  </div>
</Section>
<Section title="Changes">
  <div class="lines">
    <p class="small secondary">
      What was changed in the configuration, and how many changes a node still had to receive. One usually
      arrives {measurements.usualDelayMs} ms after it is made.
    </p>
    <LineChart
      title="Changes"
      note="per {stepNames[measurements.period]}"
      series={changes}
      least={4}
      format={String}
      {measurements}
      {reading}
    />
  </div>
</Section>
<Section title="Time between the nodes">
  <div class="lines">
    <p class="small secondary">How long a message takes there and back.</p>
    <LineChart title="Time there and back" series={links} format={formatMilliseconds} {measurements} {reading} />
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
