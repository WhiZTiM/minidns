<script lang="ts" module>
  import type { Snippet } from 'svelte'

  // Where a column goes on a phone: at the start or the end of one of three lines, of which 'title' is the first.
  // 'more' is one tap on the row away.
  type PhonePlace = 'title' | 'title-end' | 'second' | 'second-end' | 'third' | 'more'

  export type Column<Row> = {
    title: string
    // In percent. The columns without one share the rest.
    width?: number
  } & ({ kind?: 'name' | 'number'; phone: PhonePlace } | { kind: 'action'; phone?: 'more' }) &
    // A cell also gets the place of its column, for a page with one snippet for several columns.
    ({ text: (row: Row) => string; cell?: never } | { cell: Snippet<[Row, number]>; text?: never })
</script>

<script lang="ts" generics="Row, Group extends { title: string; rows: Row[] }">
  import { MediaQuery } from 'svelte/reactivity'
  import Button from './Button.svelte'
  import { isPhone } from './isPhone'
  import { keepRowFocus } from './keepRowFocus'
  import LoadingRows from './LoadingRows.svelte'
  import { isInModal } from './modalContext'
  import TableRow from './TableRow.svelte'
  import Text from './Text.svelte'
  import type { Action, Content } from './types'

  type Props = {
    label: string
    columns: Column<Row>[]
    // Not used twice in the table, also not in two groups.
    getKey: (row: Row) => string
    // The drawer or page that shows the whole row, with the columns that are 'more'.
    detailHref?: (row: Row) => string
    waitingFor?: string
    // What is wrong with a row, under it.
    hasBelow?: (row: Row) => boolean
    below?: Snippet<[Row]>
    // What is shown: "The 20 newest."
    footer?: Content
    loadMore?: Action
  } & (
    // Undefined while they load.
    | { rows: Row[] | undefined; groups?: undefined; groupNote?: undefined; groupLink?: undefined }
    | {
        groups: Group[] | undefined
        rows?: undefined
        groupNote?: Snippet<[Group]>
        groupLink?: (group: Group) => Action | undefined
      }
  )
  let {
    label,
    columns,
    rows,
    groups,
    groupNote,
    groupLink,
    getKey,
    detailHref,
    waitingFor,
    hasBelow,
    below,
    footer,
    loadMore,
  }: Props = $props()

  const isMedium = new MediaQuery('(width < 1000px)')
  const isStacked = $derived(isPhone.current || (isMedium.current && columns.length >= 5))
  // A drawer is a frame already, and a phone has no room for one.
  const isInDrawer = isInModal()
  const isFramed = $derived(!isStacked && !isInDrawer)
</script>

{#snippet row(row: Row)}
  {const isBelowShown = $derived(hasBelow?.(row) ?? false)}
  <TableRow
    {columns}
    {row}
    {isStacked}
    {isFramed}
    rowKey={getKey(row)}
    detailHref={detailHref?.(row)}
    hasBelow={isBelowShown}
  />
  {#if below && isBelowShown}
    <!-- svelte-ignore a11y_no_redundant_roles -->
    <tr role="row" class="below"><td role="cell" colspan={columns.length}>{@render below(row)}</td></tr>
  {/if}
{/snippet}

<div>
  <div class={{ framed: isFramed }}>
    <!-- The roles are written out because a browser drops them when a table is laid out as a grid. -->
    <!-- svelte-ignore a11y_no_redundant_roles -->
    <table role="table" aria-label={label} aria-colcount={columns.length} class={{ stacked: isStacked }}>
      <thead role="rowgroup" class={{ 'visually-hidden': isStacked }}>
        <tr role="row">
          {#each columns as column, index (column.title)}
            <th
              role="columnheader"
              scope="col"
              aria-colindex={index + 1}
              class={column.kind}
              style:width={column.width && `${column.width}%`}
            >
              <span class={{ 'visually-hidden': column.kind === 'action' }}>{column.title}</span>
            </th>
          {/each}
        </tr>
      </thead>
      <tbody role="rowgroup" {@attach keepRowFocus}>
        {#if rows}
          {#each rows as entry (getKey(entry))}{@render row(entry)}{/each}
        {:else if groups}
          {#each groups as group (group.title)}
            {const link = $derived(groupLink?.(group))}
            <tr role="row" class="group">
              <th role="rowheader" scope="colgroup" colspan={columns.length}>
                <div>
                  <span><strong>{group.title}</strong> {@render groupNote?.(group)}</span>
                  {#if link}
                    {#if link.href}<a href={link.href}>{link.text}</a>
                    {:else}<Button look="link" disabled={link.disabled} onclick={link.onChoose}>{link.text}</Button>{/if}
                  {/if}
                </div>
              </th>
            </tr>
            {#each group.rows as entry (getKey(entry))}{@render row(entry)}{/each}
          {/each}
        {/if}
      </tbody>
    </table>
    {#if !rows && !groups}<div class="loading"><LoadingRows {waitingFor} /></div>{/if}
  </div>
  {#if footer || loadMore}
    <div class="footer small secondary">
      {#if footer}<div class="lines"><Text content={footer} /></div>{/if}
      {#if loadMore}
        <Button href={loadMore.href} disabled={loadMore.disabled} onclick={loadMore.onChoose}>{loadMore.text}</Button>
      {/if}
    </div>
  {/if}
</div>

<style>
  table {
    width: 100%;
    border-spacing: 0;
    table-layout: fixed;
  }

  thead th {
    padding: 0 16px 6px 0;
    border-bottom: 1px solid var(--line-strong);
    color: var(--text-caption);
    font: 600 var(--type-caption) var(--font-text);
    text-align: left;
    vertical-align: bottom;
  }

  thead th:last-child {
    padding-right: 0;
  }

  thead .number,
  thead .action {
    text-align: right;
  }

  .group th {
    padding: 20px 0 6px;
    border-bottom: 1px solid var(--line-strong);
    color: var(--text-secondary);
    font: 400 var(--type-small) var(--font-text);
    text-align: left;
  }

  .group div {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 16px;
  }

  .group :global(:is(a, button)) {
    flex: none;
  }

  .group strong {
    margin-right: 6px;
    color: var(--text);
  }

  .below td {
    padding: 0 0 12px;
    border-bottom: 1px solid var(--line);
  }

  .framed {
    overflow: clip;
    border: 1px solid var(--line-strong);
    border-radius: var(--radius-surface);
  }

  .framed thead th {
    padding: 8px 12px;
    background: var(--panel);
  }

  .framed .group th {
    padding: 10px 12px;
    border-bottom-color: var(--line);
    background: var(--panel);
  }

  .framed .below td {
    padding-inline: 12px;
  }

  /* The frame is the last line. */
  .framed .below:last-child td,
  .framed .loading :global(.placeholder:last-child) {
    border-bottom: 0;
  }

  .framed .loading :global(.placeholder) {
    padding-inline: 12px;
  }

  .framed .loading :global(p:not(:empty)) {
    margin: 0;
    padding: 12px;
    border-top: 1px solid var(--line);
  }

  .stacked,
  .stacked > tbody,
  .stacked > tbody > :is(.group, .below),
  .stacked > tbody > .group > th,
  .stacked > tbody > .below > td {
    display: block;
  }

  .stacked > tbody {
    border-top: 1px solid var(--line-strong);
  }

  /* The first line of the placeholders is the line under the titles. */
  .loading {
    margin-top: -1px;
  }

  .footer {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
    padding-top: 12px;
  }

  .footer .lines {
    max-width: 640px;
    text-wrap: pretty;
  }
</style>
