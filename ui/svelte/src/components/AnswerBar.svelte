<script lang="ts">
  import { formatCount, formatPercent } from '../format'
  import { getAnswers, type Dashboard } from '../mockRedesign'
  import PageLink from './PageLink.svelte'

  let { dashboard }: { dashboard: Dashboard } = $props()

  const answers = $derived(getAnswers(dashboard))
  const parts = $derived([
    { kind: 'cache', text: 'From cache', count: answers.cache },
    { kind: 'upstream', text: 'Asked upstream', count: answers.upstream },
    { kind: 'blocked', text: 'Blocked', count: answers.blocked },
  ])
  const columns = $derived(parts.map((part) => `${part.count}fr`).join(' '))
</script>

<!-- Svelte sets the custom property from the script, which the Content-Security-Policy allows. -->
<div class="answers" style:--columns={columns}>
  <h3 class="small-heading">How they were answered</h3>
  <div class="bar" aria-hidden="true">
    {#each parts as part (part.kind)}<div class={part.kind}></div>{/each}
  </div>
  <ul>
    {#each parts as part (part.kind)}
      <li>
        <span class={['square', part.kind]}></span>
        <span class="text">{part.text}</span>
        <PageLink class="quiet-link number count">{formatCount(part.count)}</PageLink><span class="share number"
          >{formatPercent(part.count / dashboard.queries)}</span
        >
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
    border-radius: var(--radius-segment);
  }

  li {
    display: flex;
    align-items: center;
    gap: 8px;
    /* The line under a row is not part of its height. */
    box-sizing: content-box;
    min-height: 32px;
    border-bottom: 1px solid var(--line);
  }

  .text {
    flex: 1;
  }

  li :global(.count) {
    font-weight: 600;
  }

  .share {
    width: 48px;
    color: var(--ink2);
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
      font-size: 15px;
      white-space: nowrap;
    }

    .square {
      display: none;
    }

    .text {
      display: block;
      color: var(--ink2);
      font-size: var(--small-size);
      line-height: var(--small-line);
    }

    .share {
      margin-left: 8px;
    }
  }
</style>
