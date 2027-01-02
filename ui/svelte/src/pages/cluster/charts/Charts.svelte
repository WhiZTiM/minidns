<!-- What the nodes measured about themselves and each other. The address has the period and the node. -->
<script lang="ts">
  import { load } from '../../../api/load.svelte'
  import { getMeasurements, type Period } from '../../../api/measurements'
  import { poll } from '../../../api/poll.svelte'
  import { formatTime } from '../../../format'
  import { getFrame } from '../../../frame'
  import { getChoice, route, setQuery } from '../../../routing.svelte'
  import Button from '../../../ui/Button.svelte'
  import EmptyState from '../../../ui/EmptyState.svelte'
  import LoadingRows from '../../../ui/LoadingRows.svelte'
  import Select from '../../../ui/Select.svelte'
  import Verdict from '../../../ui/Verdict.svelte'
  import ClusterCharts from './ClusterCharts.svelte'
  import { listClusterValues, listNodeValues } from './listValues'
  import NodeCharts from './NodeCharts.svelte'
  import { periods } from './times'
  import ValueTable from './ValueTable.svelte'

  const frame = getFrame()

  let isTableShown = $state(false)

  const period = $derived(getChoice('period', periods) ?? '24h')
  const nodes = $derived(frame.cluster.nodes)
  const isAlone = $derived(nodes.length === 1)
  // A node that is not in the cluster, or no more, is not a choice.
  const chosen = $derived(isAlone ? nodes[0] : nodes.find(({ name }) => name === route.query.get('node')))
  const loaded = load(() => getMeasurements(period))
  const measurements = $derived(loaded.data)
  const measured = $derived(chosen && measurements?.nodes[chosen.name])
  const isSilent = $derived(chosen?.silentMinutes !== undefined)

  poll(60, loaded.reload)
</script>

{#if measurements}
  <div class="controls">
    <Select
      label="Period"
      isCompact
      bind:value={() => period, (value: Period) => setQuery({ period: value === '24h' ? undefined : value })}
      options={Object.entries(periods).map(([value, text]) => ({ value: value as Period, text }))}
    />
    {#if !isAlone}
      <Select
        label="Node"
        isCompact
        bind:value={() => chosen?.name ?? 'all', (value) => setQuery({ node: value === 'all' ? undefined : value })}
        options={[{ value: 'all', text: 'All nodes' }, ...nodes.map(({ name }) => ({ value: name, text: name }))]}
      />
    {/if}
    {#if !isSilent}
      <span class="switch small">
        <Button look="link" onclick={() => (isTableShown = !isTableShown)}>
          {isTableShown ? 'Show as charts' : 'Show as table'}
        </Button>
      </span>
    {/if}
  </div>
  {#if chosen && isSilent}
    <Verdict kind="bad" title="{chosen.name} does not answer.">
      Each node keeps its own measurements, so those of {chosen.name} can be read again when it is back. It last answered
      at {formatTime(Date.now() - chosen.silentMinutes! * 60_000)}.
    </Verdict>
  {:else if chosen && measured}
    {#if isTableShown}
      <ValueTable label="Measurements of {chosen.name}" columns={listNodeValues(measured)} {measurements} />
    {:else}
      <NodeCharts name={chosen.name} node={measured} {measurements} />
    {/if}
  {:else if isTableShown}
    <ValueTable label="Measurements of the cluster" columns={listClusterValues(measurements)} {measurements} />
  {:else}
    <ClusterCharts {measurements} />
  {/if}
  {#if !isSilent}<p class="small caption">Each node measures itself, and keeps the last 30 days.</p>{/if}
{:else if loaded.error}
  <EmptyState
    kind="failed"
    title="The measurements could not be loaded."
    action={{ text: 'Retry', onChoose: loaded.reload }}
  >
    {loaded.error.message}
  </EmptyState>
{:else}
  <LoadingRows waitingFor="the nodes" />
{/if}

<style>
  .controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }

  .switch {
    margin-left: auto;
  }
</style>
