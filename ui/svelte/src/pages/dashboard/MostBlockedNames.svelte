<script lang="ts">
  import { formatCount } from '../../format'
  import type { Dashboard } from '../../mockRedesign'
  import { pages } from '../../pageLinks'
  import Button from '../../ui/Button.svelte'
  import Section from '../../ui/Section.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'

  type BlockedName = Dashboard['topBlocked'][number]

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
  <a class="quiet" href={pages.queryLog}>{formatCount(blocked.queries)}</a>
{/snippet}
{#snippet why(blocked: BlockedName)}
  <Button look="link" aria-label="Why? {blocked.name}" onclick={() => onExplain(blocked.name)}>Why?</Button>
{/snippet}

<Section title="Most blocked names">
  {#snippet aside()}<a href={pages.queryLog}>All blocked queries</a>{/snippet}
  <Table label="Most blocked names" {columns} rows={names} getKey={(blocked) => blocked.name} />
</Section>
