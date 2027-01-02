<script lang="ts">
  import type { Stats } from '../../api/stats'
  import { formatCount, formatPercent } from '../../format'
  import Swatch from '../../ui/Swatch.svelte'

  let { stats }: { stats: Stats } = $props()

  const parts = $derived([
    { color: 'var(--bar-cache)', text: 'From cache', count: stats.answers.cache, result: 'cache' },
    { color: 'var(--bar-upstream)', text: 'Asked upstream', count: stats.answers.upstream, result: 'upstream' },
    { color: 'var(--mark-blocked)', text: 'Blocked', count: stats.answers.blocked, result: 'blocked' },
  ])
  const columns = $derived(parts.map((part) => `${part.count}fr`).join(' '))
  const labelColumns = $derived(parts.map((part) => `minmax(max-content, ${part.count}fr)`).join(' '))
</script>

<!-- Svelte sets the custom property from the script, which the Content-Security-Policy allows. -->
<div class="answers" style:--columns={columns} style:--label-columns={labelColumns}>
  <h3 class="small caption">How they were answered</h3>
  <div class="bar" aria-hidden="true">
    {#each parts as part (part.text)}<div style:background={part.color}></div>{/each}
  </div>
  <ul>
    {#each parts as part (part.text)}
      <li>
        <span class="swatch"><Swatch color={part.color} /></span>
        <span class="text">{part.text}</span>
        <a class="quiet" href="/query-log?result={part.result}">{formatCount(part.count)}</a>
        <span class="share">{formatPercent(part.count / stats.queries)}</span>
      </li>
    {/each}
  </ul>
</div>

<style>
  .answers {
    flex: 1;
    min-width: 0;
  }

  .bar {
    display: grid;
    grid-template-columns: var(--columns);
    gap: 2px;
    height: 12px;
    margin: 8px 0;
  }

  .bar > div {
    border-radius: 2px;
    forced-color-adjust: none;
  }

  li {
    display: flex;
    align-items: center;
    gap: 8px;
    /* The line under a row is not part of its height. */
    box-sizing: content-box;
    min-height: 2rem;
    border-bottom: 1px solid var(--line);
    font-variant-numeric: tabular-nums;
  }

  .text {
    flex: 1;
  }

  .swatch {
    display: flex;
  }

  .quiet {
    font-weight: 600;
  }

  .share {
    width: 3rem;
    color: var(--text-secondary);
    text-align: right;
  }

  /* Each label starts at the left edge of its part of the bar, unless a small part leaves no room for it. */
  @media (width >= 1120px) {
    ul {
      display: grid;
      grid-template-columns: var(--label-columns);
      gap: 2px 12px;
    }

    li {
      display: block;
      min-height: 0;
      border: 0;
      font-size: 0.9375rem;
    }

    .swatch {
      display: none;
    }

    .text {
      display: block;
      color: var(--text-secondary);
      font: 400 var(--type-small) var(--font-text);
    }

    .share {
      margin-left: 4px;
    }
  }
</style>
