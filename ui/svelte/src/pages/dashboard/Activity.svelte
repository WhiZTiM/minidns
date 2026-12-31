<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { NodeName, Range, Stats } from '../../api/stats'
  import { formatCount, formatNames } from '../../format'
  import Select from '../../ui/Select.svelte'
  import Status from '../../ui/Status.svelte'
  import AnswerBar from './AnswerBar.svelte'
  import { nodeNames, ranges } from './choices'
  import QueriesChart from './QueriesChart.svelte'

  interface Props {
    stats: Stats
    node: NodeName
    range: Range
    // At the end of the row of the selects.
    aside?: Snippet
  }
  let { stats, node = $bindable(), range = $bindable(), aside }: Props = $props()

  function getOptions<Value extends string>(texts: Record<Value, string>) {
    return Object.entries<string>(texts).map(([value, text]) => ({ value: value as Value, text }))
  }
</script>

<section aria-label="Activity">
  <div class="controls">
    <div class="row">
      <div class="selects">
        <Select label="Period" isCompact options={getOptions(ranges)} bind:value={range} />
        <Select label="Node" isCompact options={getOptions(nodeNames)} bind:value={node} />
      </div>
      {@render aside?.()}
    </div>
    {#if stats.missing.length > 0 && node === 'all'}
      <p class="small">
        <Status kind="warn">
          These numbers cover {formatNames(Object.keys(stats.queriesByNode))} only.
          {formatNames(stats.missing)} did not answer.
        </Status>
      </p>
    {/if}
  </div>

  <div class="totals">
    <div>
      <div class="figure"><a class="quiet" href="/query-log">{formatCount(stats.queries)}</a></div>
      <div class="secondary">
        queries from
        <a class="quiet" href="/client-groups">{stats.clients} {stats.clients === 1 ? 'client' : 'clients'}</a>
      </div>
    </div>
    <AnswerBar {stats} />
  </div>
  <p class="small secondary speed">
    A typical answer takes {stats.answerMs} ms, or {stats.upstreamMs} ms when minidns has to ask upstream.
    The cache holds {stats.cacheUsedMB} of {stats.cacheSizeMB} MB.
  </p>

  <QueriesChart buckets={stats.buckets} {range} />
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .controls {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 16px;
  }

  .selects {
    display: flex;
    gap: 8px;
  }

  .totals {
    display: flex;
    flex-direction: column;
    gap: 16px;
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
