<script lang="ts">
  import type { Check } from '../../api/health'
  import { formatAge } from '../../format'
  import { getFrame } from '../../frame'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import type { Action } from '../../ui/types'

  interface Props {
    groups: { title: string; checks: Check[] }[]
    footer?: string
    loadMore?: Action
  }
  let { groups, footer, loadMore }: Props = $props()

  const { cluster } = getFrame()

  // A single node needs no column that names it.
  const columns: Column<Check>[] = [
    { title: 'Check', cell: check, width: 42.5, phone: 'title', opened: advice },
    ...(cluster.nodes.length > 1 ? [{ title: 'On', cell: where, width: 13.5, phone: 'second' as const }] : []),
    { title: 'Since', cell: since, width: 17, phone: 'second-end' },
    { title: 'Details', cell: details, phone: 'third' },
  ]
  const filled = $derived(groups.filter((group) => group.checks.length > 0))
</script>

{#snippet code({ name }: Check)}<code class="caption">{name}</code>{/snippet}
{#snippet check({ text, result }: Check)}
  <Status kind={result === 'passing' ? 'ok' : result}>
    {#if result === 'bad'}<strong>{text}</strong>{:else}{text}{/if}
  </Status>
{/snippet}
{#snippet where({ nodes }: Check)}
  {nodes.length === cluster.nodes.length ? `All ${nodes.length} nodes` : nodes.join(', ')}
{/snippet}
{#snippet since({ since }: Check)}{#if since}{formatAge(since)}{/if}{/snippet}
{#snippet details(check: Check)}
  {const link = $derived(check.advice?.link)}
  {#if link}<a href={link.href}>{link.text}</a>{:else}<span class="small">{@render code(check)}</span>{/if}
{/snippet}
{#snippet advice(check: Check)}
  <p class="under-words small secondary">{check.advice?.text} {#if check.advice?.link}{@render code(check)}{/if}</p>
{/snippet}

<Table
  label="Checks"
  {columns}
  groups={filled.map(({ title, checks }) => ({ title, rows: checks }))}
  getKey={({ name }) => name}
  canOpen={({ advice }) => advice !== undefined}
  {footer}
  {loadMore}
/>
