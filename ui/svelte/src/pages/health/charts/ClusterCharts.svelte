<!-- How the nodes work together, and how changes reach them. -->
<script lang="ts">
  import type { Measurements } from '../../../api/measurements'
  import Section from '../../../ui/Section.svelte'
  import Swatch from '../../../ui/Swatch.svelte'
  import { getSeriesColor } from './draw'
  import LineChart, { type Series } from './LineChart.svelte'
  import { listClusterValues } from './listValues'
  import Measured from './Measured.svelte'
  import { Reading } from './reading.svelte'
  import StateChart from './StateChart.svelte'
  import { stepNames } from './times'
  import { formatMilliseconds } from './units'

  const reading = new Reading()

  function listChanges({ states, changes, missingChanges }: Measurements): Series[] {
    const names = Object.keys(states)
    return [
      { name: 'Made', color: 'var(--text)', values: changes },
      ...Object.entries(missingChanges).map(([name, values]) => ({
        name: `Missing on ${name}`,
        color: getSeriesColor(names.indexOf(name)),
        values,
      })),
    ]
  }

  function listLinks({ links }: Measurements): Series[] {
    return links.map(({ from, to, ms }, place) => ({
      name: `${from} to ${to}`,
      color: getSeriesColor(place),
      values: ms,
      missing: 'No answer',
    }))
  }
</script>

<Measured label="Measurements of the cluster" listValues={listClusterValues}>
  {#snippet charts(measurements)}
    <Section title="Who was primary">
      <div class="lines">
        <p class="key small secondary">
          <span><Swatch color="var(--bar-cache)" />Primary</span>
          <span><Swatch color="var(--line)" />Standby</span>
          <span><Swatch color="var(--danger-tint)" borderColor="var(--danger-line)" />No answer</span>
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
          series={listChanges(measurements)}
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
        <LineChart
          title="Time there and back"
          series={listLinks(measurements)}
          format={formatMilliseconds}
          {measurements}
          {reading}
        />
      </div>
    </Section>
  {/snippet}
</Measured>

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
</style>
