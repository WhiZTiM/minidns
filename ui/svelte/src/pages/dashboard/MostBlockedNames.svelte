<script lang="ts">
  import type { Stats } from '../../api/stats'
  import { formatCount } from '../../format'
  import Button from '../../ui/Button.svelte'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  type BlockedName = Stats['topBlocked'][number]

  let { names, onExplain }: { names: BlockedName[]; onExplain: (name: string) => void } = $props()

  const columns: Column<BlockedName>[] = [
    { title: 'Name', kind: 'name', width: 46, phone: 'title', text: (blocked) => blocked.name },
    { title: 'Blocked by list', width: 24, phone: 'second', cell: list },
    { title: 'Queries', kind: 'number', width: 16, phone: 'title-end', cell: queries },
    { title: 'Actions', kind: 'action', cell: why },
  ]
</script>

{#snippet list(blocked: BlockedName)}
  <span class="secondary"><span class="only-phone">{'List: '}</span>{blocked.list}</span>
{/snippet}
{#snippet queries(blocked: BlockedName)}
  <a class="quiet" href="/query-log?name={blocked.name}">{formatCount(blocked.queries)}</a>
{/snippet}
{#snippet why(blocked: BlockedName)}
  <Button look="link" aria-label="Why? {blocked.name}" onclick={() => onExplain(blocked.name)}>Why?</Button>
{/snippet}

<Section title="Most blocked names">
  {#snippet aside()}<a href="/query-log?result=blocked">All blocked queries</a>{/snippet}
  {#if names.length > 0}
    <Table label="Most blocked names" {columns} rows={names} getKey={(blocked) => blocked.name} />
  {:else}
    <p class="secondary">Nothing was blocked in this time.</p>
  {/if}
</Section>
