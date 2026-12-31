<script lang="ts">
  import { formatCount, formatPercent } from '../../format'
  import { getAnswers, type Dashboard } from '../../mockRedesign'
  import { pages } from '../../pageLinks'
  import Swatch from './Swatch.svelte'

  let { dashboard }: { dashboard: Dashboard } = $props()

  const answers = $derived(getAnswers(dashboard))
  const parts = $derived([
    { color: 'var(--bar-cache)', text: 'From cache', count: answers.cache },
    { color: 'var(--bar-upstream)', text: 'Asked upstream', count: answers.upstream },
    { color: 'var(--mark-blocked)', text: 'Blocked', count: answers.blocked },
  ])
  const columns = $derived(parts.map((part) => `${part.count}fr`).join(' '))
</script>

<!-- Svelte sets the custom property from the script, which the Content-Security-Policy allows. -->
<div class="answers" style:--columns={columns}>
  <h3 class="small caption">How they were answered</h3>
  <div class="bar" aria-hidden="true">
    {#each parts as part (part.text)}<div style:background={part.color}></div>{/each}
  </div>
  <ul>
    {#each parts as part (part.text)}
      <li>
        <span class="swatch"><Swatch color={part.color} /></span>
        <span class="text">{part.text}</span>
        <a class="quiet" href={pages.queryLog}>{formatCount(part.count)}</a>
        <span class="share">{formatPercent(part.count / dashboard.queries)}</span>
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

  /* Each label starts at the left edge of its part of the bar. */
  @media (width >= 1120px) {
    ul {
      display: grid;
      grid-template-columns: var(--columns);
      gap: 2px;
    }

    li {
      display: block;
      min-width: 0;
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
