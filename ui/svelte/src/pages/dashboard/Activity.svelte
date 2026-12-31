<script lang="ts">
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
  }
  let { stats, node = $bindable(), range = $bindable() }: Props = $props()

  const isFresh = $derived(stats.queries === 0)

  function getOptions<Value extends string>(texts: Record<Value, string>) {
    return Object.entries<string>(texts).map(([value, text]) => ({ value: value as Value, text }))
  }
</script>

<section aria-label="Activity">
  <div class="controls">
    <div class="selects">
      <Select label="Period" isCompact options={getOptions(ranges)} bind:value={range} />
      {#if !isFresh}<Select label="Node" isCompact options={getOptions(nodeNames)} bind:value={node} />{/if}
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

  {#if !isFresh}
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
  {/if}

  <QueriesChart buckets={stats.buckets} {range} isEmpty={isFresh} />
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
