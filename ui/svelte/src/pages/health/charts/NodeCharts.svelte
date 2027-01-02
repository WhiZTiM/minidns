<!-- How fast each node answers, and what its machine has to do. Each chart has a line for every chosen node. -->
<script lang="ts">
  import type { Measurements, Values } from '../../../api/measurements'
  import { getFrame } from '../../../frame'
  import { route, setQuery } from '../../../routing.svelte'
  import MultiSelect from '../../../ui/MultiSelect.svelte'
  import Section from '../../../ui/Section.svelte'
  import { getSeriesColor } from './draw'
  import LineChart, { type Series } from './LineChart.svelte'
  import { listNodeValues } from './listValues'
  import Measured from './Measured.svelte'
  import { Reading } from './reading.svelte'
  import { stepNames } from './times'
  import { formatDegrees, formatGB, formatMB, formatMilliseconds, formatShare } from './units'

  const frame = getFrame()
  const reading = new Reading()

  const allNames = $derived(frame.cluster.nodes.map(({ name }) => name))
  // The address may name a node that is not in the cluster, or no more.
  const chosen = $derived.by(() => {
    const asked = route.query.get('nodes')?.split(',') ?? []
    return allNames.filter((name) => asked.includes(name))
  })
  const names = $derived(chosen.length > 0 ? chosen : allNames)

  function listSeries({ nodes, times }: Measurements, getValues: (name: string) => Values | undefined): Series[] {
    return names.map((name) => {
      const values = nodes[name] && getValues(name)
      return {
        name,
        // It stays the same when other nodes are chosen.
        color: getSeriesColor(allNames.indexOf(name)),
        values: values ?? times.map(() => null),
        missing: nodes[name] ? (values ? 'No data' : 'Not known') : 'No answer',
      }
    })
  }
</script>

<Measured label="Measurements of the nodes" listValues={(measurements) => listNodeValues(measurements, names)}>
  {#snippet choice()}
    {#if allNames.length > 1}
      <MultiSelect
        label="Nodes"
        unit="nodes"
        bind:value={() => chosen, (names) => setQuery({ nodes: names.join(',') || undefined })}
        options={allNames}
      />
    {/if}
  {/snippet}
  {#snippet charts(measurements)}
    {const { dns, nodes, memoryLimitMB } = $derived(measurements)}
    {const shared = $derived({ measurements, reading })}
    {const step = $derived(`per ${stepNames[measurements.period]}`)}
    <Section title="DNS">
      <div class="charts">
        <LineChart
          {...shared}
          title="Answer time"
          note="usual"
          least={20}
          series={listSeries(measurements, (name) => dns[name].usualMs)}
          format={formatMilliseconds}
        />
        <LineChart
          {...shared}
          title="Slow answers"
          note="1 in 100 is slower"
          series={listSeries(measurements, (name) => dns[name].slowMs)}
          format={formatMilliseconds}
        />
        <LineChart
          {...shared}
          title="Queries"
          note={step}
          least={10}
          series={listSeries(measurements, (name) => dns[name].queries)}
          format={String}
        />
        <LineChart
          {...shared}
          title="Failed answers"
          note={step}
          least={10}
          series={listSeries(measurements, (name) => dns[name].failed)}
          format={String}
        />
      </div>
    </Section>
    <Section title={allNames.length > 1 ? 'Machines' : 'Machine'}>
      <div class="charts">
        <LineChart
          {...shared}
          title="CPU"
          least={10}
          series={listSeries(measurements, (name) => nodes[name].cpu)}
          format={formatShare}
        />
        <LineChart
          {...shared}
          title="Temperature"
          from={20}
          least={90}
          series={listSeries(measurements, (name) => nodes[name].temperature)}
          format={formatDegrees}
        />
        <LineChart
          {...shared}
          title="Memory"
          limit={memoryLimitMB}
          series={listSeries(measurements, (name) => nodes[name].memoryMB)}
          format={formatMB}
        />
        <LineChart
          {...shared}
          title="Free disk space"
          series={listSeries(measurements, (name) => nodes[name].freeDiskGB)}
          format={formatGB}
        />
      </div>
    </Section>
  {/snippet}
</Measured>

<style>
  .charts {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 24px;
  }

  @media (width < 768px) {
    .charts {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
