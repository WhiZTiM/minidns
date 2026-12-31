<script lang="ts">
  import { formatCount, formatNames } from '../../format'
  import type { Dashboard, MockState, NodeName, Range } from '../../mockRedesign'
  import { pages } from '../../pageLinks'
  import { getNodeNames } from '../../summary'
  import Select from '../../ui/Select.svelte'
  import Status from '../../ui/Status.svelte'
  import AnswerBar from './AnswerBar.svelte'
  import QueriesChart from './QueriesChart.svelte'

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
      <Select label="Period" isCompact options={ranges} bind:value={range} />
      {#if !isFresh}<Select label="Node" isCompact options={nodes} bind:value={node} />{/if}
    </div>
    {#if state === 'degraded' && node === 'all'}
      <p class="small">
        <Status kind="warn">
          These numbers cover {formatNames(nodeNames.answering)} only. {formatNames(nodeNames.missing)} did not answer.
        </Status>
      </p>
    {/if}
  </div>

  {#if !isFresh}
    <div class="totals">
      <div>
        <div class="figure"><a class="quiet" href={pages.queryLog}>{formatCount(dashboard.queries)}</a></div>
        <div class="secondary">
          queries from <a class="quiet" href={pages.clientGroups}>{dashboard.clients} clients</a>
        </div>
      </div>
      <AnswerBar {dashboard} />
    </div>
    <p class="small secondary speed">
      A typical answer takes {dashboard.answerMs} ms, or {dashboard.upstreamMs} ms when minidns has to ask upstream.
      The cache holds {dashboard.cacheUsedMB} of {dashboard.cacheSizeMB} MB.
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

  .totals {
    display: flex;
    flex-direction: column;
    gap: 24px 64px;
  }

  .figure {
    font: 600 2.5rem / 2.75rem var(--font-text);
    font-variant-numeric: tabular-nums;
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
      display: grid;
      grid-auto-columns: minmax(0, 1fr);
      grid-auto-flow: column;
    }

    .figure {
      font-size: 2rem;
      line-height: 2.25rem;
    }
  }
</style>
