<!-- The versions of each item beside each other. What is not kept is struck through. -->
<script lang="ts">
  import type { ConflictItem, Merge } from '../../api/conflicts'
  import Table, { type Column } from '../../ui/Table.svelte'

  interface Props {
    merge: Merge
    items: ConflictItem[]
    // Left out for a person who cannot choose.
    choices?: Record<string, number>
    // It stands above the table already.
    isTitleHidden?: boolean
  }
  let { merge, items, choices, isTitleHidden }: Props = $props()

  interface Row {
    item: ConflictItem
    title: string
    // Left out for the line that says who changed it.
    values?: ConflictItem['parts'][number]['values']
    isSame: boolean
  }

  const clockNote = 'Each time is by the clock of its own node, and the clocks may differ.'
  const phonePlaces = ['second', 'third'] as const

  const columns = $derived<Column<Row>[]>([
    { title: 'Part', cell: part, width: 28, phone: 'title' },
    ...merge.sides.map(({ node }, place) => ({
      title: `${node}’s side`,
      cell: side,
      phone: phonePlaces[place] ?? ('more' as const),
    })),
  ])

  function getRows(item: ConflictItem): Row[] {
    const parts = item.parts.map(({ title, values }) => ({
      item,
      title,
      values,
      isSame: values.every((value) => value.text === values[0].text),
    }))
    return [...parts, { item, title: 'Changed by', isSame: false }]
  }
</script>

{#snippet part({ title, isSame }: Row)}
  {#if isSame}<span class="secondary">{title}</span>{:else}<strong>{title}</strong>{/if}
{/snippet}
{#snippet content({ item, values }: Row, place: number)}
  {#if values}
    {#if values[place].isName}<code>{values[place].text}</code>{:else}{values[place].text}{/if}
  {:else}
    {item.changes[place].by}, at {item.changes[place].time}
  {/if}
{/snippet}
<!-- The first column is the part. -->
{#snippet side(row: Row, column: number)}
  {const place = $derived(column - 1)}
  {const isKept = $derived(!choices || choices[row.item.id] === place)}
  {#if row.isSame}
    {#if place === 0}
      <span class="secondary">{@render content(row, 0)} <span class="small">the same on both</span></span>
    {/if}
  {:else}
    <span class="only-phone">{merge.sides[place].node}:</span>
    {#if isKept}{@render content(row, place)}
    {:else}<s class="caption">{@render content(row, place)}</s>{/if}
  {/if}
{/snippet}
{#snippet itemName({ item }: { item: ConflictItem })}{#if item.name}<code>{item.name}</code>{/if}{/snippet}

{#if isTitleHidden}
  <Table label="Versions" {columns} rows={items.flatMap(getRows)} getKey={({ title }) => title} footer={clockNote} />
{:else}
  <Table
    label="Versions"
    {columns}
    groups={items.map((item) => ({ title: item.title, item, rows: getRows(item) }))}
    groupNote={itemName}
    getKey={({ item, title }) => `${item.id} ${title}`}
    footer={clockNote}
  />
{/if}
