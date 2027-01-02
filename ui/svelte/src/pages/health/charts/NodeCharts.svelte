<!-- How fast each node answers, and what its machine has to do. Each chart has a row for every chosen node. -->
<script lang="ts">
  import type { Measurements, Values } from '../../../api/measurements'
  import { getFrame } from '../../../frame'
  import { route, setQuery } from '../../../routing.svelte'
  import MultiSelect from '../../../ui/MultiSelect.svelte'
  import Section from '../../../ui/Section.svelte'
  import { listNodeValues } from './listValues'
  import Measured from './Measured.svelte'
  import { Reading } from './reading.svelte'
  import RowChart, { type ChartRow } from './RowChart.svelte'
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

  function listRows(
    { nodes, times }: Measurements,
    getValues: (name: string) => Values | undefined,
    format: (value: number) => string,
    kind: 'line' | 'bars' = 'line',
  ): ChartRow[] {
    return names.map((name) => {
      const values = nodes[name] && getValues(name)
      const missing = nodes[name] ? 'Not known' : 'No answer'
      return {
        title: name,
        names: [name],
        kind,
        values: values ?? times.map(() => null),
        format: (value) => (value === null ? (values ? 'No data' : missing) : format(value)),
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
    {const shared = $derived({ measurements, reading, isHalf: true, isTall: true })}
    {const step = $derived(`per ${stepNames[measurements.period]}`)}
    <Section title="DNS">
      <div class="charts">
        <RowChart
          {...shared}
          title="Answer time"
          note="usual"
          least={20}
          rows={listRows(measurements, (name) => dns[name].usualMs, formatMilliseconds)}
        />
        <RowChart
          {...shared}
          title="Slow answers"
          note="1 in 100 is slower"
          rows={listRows(measurements, (name) => dns[name].slowMs, formatMilliseconds)}
        />
        <RowChart
          {...shared}
          title="Queries"
          note={step}
          least={10}
          rows={listRows(measurements, (name) => dns[name].queries, String, 'bars')}
        />
        <RowChart
          {...shared}
          title="Failed answers"
          note={step}
          least={5}
          rows={listRows(measurements, (name) => dns[name].failed, String, 'bars')}
        />
      </div>
    </Section>
    <Section title={allNames.length > 1 ? 'Machines' : 'Machine'}>
      <div class="charts">
        <RowChart
          {...shared}
          title="CPU"
          least={12}
          rows={listRows(measurements, (name) => nodes[name].cpu, formatShare)}
        />
        <RowChart
          {...shared}
          title="Temperature"
          from={20}
          least={90}
          rows={listRows(measurements, (name) => nodes[name].temperature, formatDegrees)}
        />
        <RowChart
          {...shared}
          title="Memory"
          note="of {memoryLimitMB} MB"
          least={memoryLimitMB}
          rows={listRows(measurements, (name) => nodes[name].memoryMB, formatMB)}
        />
        <RowChart
          {...shared}
          title="Free disk space"
          rows={listRows(measurements, (name) => nodes[name].freeDiskGB, formatGB)}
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
