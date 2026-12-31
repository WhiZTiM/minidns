<script lang="ts">
  import type { Snippet } from 'svelte'
  import Table, { type Column } from '../ui/Table.svelte'
  import { describeValues, getDecidingStep, stepTitles, type ExplainedQuery } from './queries'

  let { query }: { query: ExplainedQuery } = $props()

  type List = ExplainedQuery['lists'][number]

  const listColumns: Column<List>[] = [
    { title: 'List', cell: listLink, width: 28, phone: 'title' },
    { title: 'Matching entry', cell: entry, phone: 'second' },
  ]

  const decidingStep = $derived(getDecidingStep(query))
</script>

{#snippet listLink(list: List)}<a href="/blocklists/{list.id}">{list.name}</a>{/snippet}
{#snippet entry(list: List)}
  <code>{list.entry}</code>{#if list.coversSubdomains}<span class="secondary">, and its subdomains</span>{/if}
{/snippet}

{#snippet client()}
  {const { address, name, groups } = $derived(query.client)}
  <code>{address}</code> is {name ? `${name}, in` : 'in'}
  {#each groups as group, index (group.id)}
    {index === 0 ? '' : index === groups.length - 1 ? ' and ' : ', '}<a class="quiet" href="/client-groups/{group.id}"
      >{group.name}</a
    >
  {:else}no group{/each}
{/snippet}

{#snippet localName()}
  {#if query.localName}
    The zone <code>{query.localName.zone}</code> has this name
    <ol class="answers">
      {#each query.localName.answers as { clients, values }, index (index)}
        {const { used } = $derived(query.localName!)}
        <li class={{ used: index === used, caption: index > used }}>
          <span>{index + 1}</span>
          <span>{clients}</span>
          <span>{index < used ? 'no match' : index === used ? `fits: ${describeValues(values)}` : 'not reached'}</span>
        </li>
      {/each}
    </ol>
  {:else}No local name{/if}
{/snippet}

{#snippet byHand()}
  {#if query.byHand}
    {query.byHand.decision === 'allow' ? 'Allowed' : 'Blocked'} for {query.byHand.clients}, by {query.byHand.decidedBy}
  {:else}Neither allowed nor blocked by hand{/if}
{/snippet}

{#snippet lists()}
  {#if query.lists.length > 0}
    On {query.lists.length} {query.lists.length === 1 ? 'list' : 'lists'}
    <div class="lists">
      <Table label="Lists with this name" columns={listColumns} rows={query.lists} getKey={(list) => list.id} />
    </div>
  {:else}On no list{/if}
{/snippet}

{#snippet upstream()}
  {#if query.upstream?.isFromCache}
    Not asked, because the answer was in the cache
  {:else if query.upstream?.failedAfterMs}
    No answer from {query.upstream.resolvers.join(' or ')}
  {:else if query.upstream?.answer}
    Answered by {query.upstream.answer.resolver} in {query.upstream.answer.tookMs} ms
  {:else if query.upstream}
    Group <a class="quiet" href="/upstreams">{query.upstream.group}</a>: {query.upstream.resolvers.join(', then ')}
  {/if}
  {#if query.upstream?.rule && !query.upstream.isFromCache}
    <div>
      Chosen by the rule
      <a class="quiet" href="/upstreams/rules/{query.upstream.rule.id}">{query.upstream.rule.name}</a>
    </div>
  {/if}
{/snippet}

{#snippet step(number: number, detail: Snippet)}
  {const isReached = $derived(number <= decidingStep || (number === 5 && query.upstream !== undefined))}
  <li class={['step', { decided: number === decidingStep, skipped: !isReached }]}>
    <span class="number" aria-hidden="true">{number}</span>
    <div class="words">
      <div class="title">
        {stepTitles[number - 1]}
        {#if number === decidingStep}<span class="small secondary">decided here</span>{/if}
      </div>
      <div class="small">
        {#if isReached}{@render detail()}{:else}{number === 5 ? 'Not asked' : 'Not reached'}{/if}
      </div>
    </div>
  </li>
{/snippet}

<ol>
  {@render step(1, client)}
  {@render step(2, localName)}
  {@render step(3, byHand)}
  {@render step(4, lists)}
  {@render step(5, upstream)}
</ol>

<style>
  .step {
    display: flex;
    gap: 12px;
    padding: 10px 0;
  }

  .step:not(:last-child) {
    border-bottom: 1px solid var(--line);
  }

  .number {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 1.375rem;
    height: 1.375rem;
    border: 1px solid var(--line-control);
    border-radius: 50%;
    font: 400 var(--type-caption) var(--font-text);
    font-variant-numeric: tabular-nums;
  }

  .decided .number {
    border-color: var(--text);
    background: var(--text);
    color: var(--page);
    font-weight: 600;
  }

  .words {
    flex: 1;
    min-width: 0;
  }

  .title {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 2px 10px;
    font-weight: 600;
    line-height: 1.375rem;
  }

  .title span {
    font-weight: 400;
  }

  .title + div {
    color: var(--text-secondary);
  }

  .skipped .number {
    border-color: var(--line-strong);
  }

  .skipped .number,
  .skipped .title,
  .skipped .title + div {
    color: var(--text-caption);
    font-weight: 400;
  }

  .lists {
    margin-top: 8px;
    color: var(--text);
    font: 400 var(--type-body) var(--font-text);
  }

  .answers {
    margin-top: 8px;
  }

  .answers li {
    display: grid;
    grid-template-columns: 1rem minmax(0, 7rem) minmax(40%, 1fr);
    gap: 8px;
  }

  .used {
    color: var(--text);
    font-weight: 600;
  }
</style>
