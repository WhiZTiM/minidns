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
    { title: 'Check', cell: check, width: 40, phone: 'title' },
    ...(cluster.nodes.length > 1 ? [{ title: 'On', text: describeNodes, width: 14, phone: 'second' as const }] : []),
    { title: 'Since', cell: since, width: 14, phone: 'second-end' },
    { title: 'What to do', cell: advice, phone: 'third' },
  ]
  const filled = $derived(groups.filter((group) => group.checks.length > 0))

  function describeNodes({ nodes }: Check) {
    return nodes.length === cluster.nodes.length ? `All ${nodes.length} nodes` : nodes.join(', ')
  }
</script>

{#snippet check({ name, text, result }: Check)}
  {#snippet code()}<code class="caption">{name}</code>{/snippet}
  <Status kind={result === 'passing' ? 'ok' : result} detail={code}>
    {#if result === 'bad'}<strong>{text}</strong>{:else}{text}{/if}
  </Status>
{/snippet}
{#snippet since({ since }: Check)}{#if since}{formatAge(since)}{/if}{/snippet}
{#snippet advice({ advice }: Check)}
  {#if advice}{advice.text} {#if advice.link}<a href={advice.link.href}>{advice.link.text}</a>{/if}{/if}
{/snippet}

<Table
  label="Checks"
  {columns}
  groups={filled.map(({ title, checks }) => ({ title, rows: checks }))}
  getKey={({ name }) => name}
  {footer}
  {loadMore}
/>
