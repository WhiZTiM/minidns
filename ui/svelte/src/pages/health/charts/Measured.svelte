<!-- Measurements of one period, as charts or as a table. The address has the period. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import { load } from '../../../api/load.svelte'
  import { getMeasurements, type Measurements, type Period } from '../../../api/measurements'
  import { poll } from '../../../api/poll.svelte'
  import { getChoice, setQuery } from '../../../routing.svelte'
  import Button from '../../../ui/Button.svelte'
  import EmptyState from '../../../ui/EmptyState.svelte'
  import LoadingRows from '../../../ui/LoadingRows.svelte'
  import Select from '../../../ui/Select.svelte'
  import { periods } from './times'
  import ValueTable, { type ValueColumn } from './ValueTable.svelte'

  interface Props {
    // What the table is about.
    label: string
    listValues: (measurements: Measurements) => ValueColumn[]
    // Beside the period.
    choice?: Snippet
    charts: Snippet<[Measurements]>
  }
  let { label, listValues, choice, charts }: Props = $props()

  let isTableShown = $state(false)

  const period = $derived(getChoice('period', periods) ?? '24h')
  const loaded = load(() => getMeasurements(period))

  poll(60, loaded.reload)
</script>

{#if loaded.data}
  <div class="controls">
    <Select
      label="Period"
      isCompact
      bind:value={() => period, (value: Period) => setQuery({ period: value === '24h' ? undefined : value })}
      options={Object.entries(periods).map(([value, text]) => ({ value: value as Period, text }))}
    />
    {@render choice?.()}
    <span class="switch small">
      <Button look="link" onclick={() => (isTableShown = !isTableShown)}>
        {isTableShown ? 'Show as charts' : 'Show as table'}
      </Button>
    </span>
  </div>
  {#if isTableShown}<ValueTable {label} columns={listValues(loaded.data)} measurements={loaded.data} />
  {:else}<div class="sections">{@render charts(loaded.data)}</div>{/if}
  <p class="small caption">Each node measures itself, and keeps the last 30 days.</p>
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
    /* Closer to the charts than one section is to the next. */
    margin-bottom: -24px;
  }

  @media (width < 768px) {
    .controls {
      margin-bottom: -12px;
    }
  }

  .sections {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 32px;
  }

  .sections > :global(section + section) {
    padding-top: 32px;
    border-top: 1px solid var(--line-strong);
  }

  .switch {
    margin-left: auto;
  }
</style>
