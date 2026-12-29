<script lang="ts">
  import { formatCount, formatNames } from '../format'
  import type { Dashboard, MockState, NodeName, Range } from '../mockRedesign'
  import { getNodeNames } from '../summary'
  import AnswerBar from './AnswerBar.svelte'
  import Mark from './Mark.svelte'
  import PageLink from './PageLink.svelte'
  import QueriesChart from './QueriesChart.svelte'
  import SelectField from './SelectField.svelte'

  interface Props {
    dashboard: Dashboard
    state: MockState
    node: NodeName
    range: Range
  }
  let { dashboard, state, node = $bindable(), range = $bindable() }: Props = $props()

  const ranges: { value: Range; text: string }[] = [
    { value: '24h', text: 'Last 24 hours' },
    { value: '7d', text: 'Last 7 days' },
  ]
  // The mock has numbers for these nodes only.
  const nodes: { value: NodeName; text: string }[] = [
    { value: 'all', text: 'All nodes' },
    { value: 'pi-1', text: 'pi-1' },
    { value: 'pi-2', text: 'pi-2' },
  ]

  const isFresh = $derived(state === 'fresh')
  const nodeNames = $derived(getNodeNames(state))
</script>

<section aria-label="Activity">
  <div class="controls">
    <div class="selects">
      <SelectField label="Period" options={ranges} bind:value={range} isStrong />
      {#if !isFresh}<SelectField label="Node" options={nodes} bind:value={node} />{/if}
    </div>
    {#if state === 'degraded' && node === 'all'}
      <p class="small caveat">
        <Mark kind="warn" />
        <span>
          These numbers cover {formatNames(nodeNames.answering)} only. {formatNames(nodeNames.missing)} did not answer.
        </span>
      </p>
    {/if}
  </div>

  {#if !isFresh}
    <div class="totals">
      <div>
        <div class="figure"><PageLink class="quiet-link number">{formatCount(dashboard.queries)}</PageLink></div>
        <div class="secondary">
          queries from <PageLink class="quiet-link">{dashboard.clients} clients</PageLink>
        </div>
      </div>
      <AnswerBar {dashboard} />
    </div>
    <p class="small secondary speed">
      A typical answer takes {dashboard.answerMs} ms, or {dashboard.upstreamMs} ms when minidns has to ask upstream. The cache
      holds {dashboard.cacheUsedMB} of {dashboard.cacheSizeMB} MB.
    </p>
  {/if}

  <QueriesChart buckets={dashboard.buckets} {range} isEmpty={isFresh} />
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px 16px;
  }

  .selects {
    display: flex;
    gap: 8px;
  }

  .caveat {
    display: flex;
    align-items: baseline;
    gap: 8px;
    text-wrap: pretty;
  }

  .totals {
    display: flex;
    flex-direction: column;
    gap: 24px 64px;
  }

  .figure {
    font-size: var(--figure-size);
    line-height: var(--figure-line);
    font-weight: 600;
    letter-spacing: -0.02em;
  }

  .speed {
    margin-top: -8px;
    text-wrap: pretty;
  }

  @media (width >= 1120px) {
    .totals {
      flex-direction: row;
      align-items: flex-end;
    }
  }

  @media (width < 768px) {
    .selects {
      flex: 1 1 100%;
    }
  }
</style>
