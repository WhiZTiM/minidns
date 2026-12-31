<!-- One row of Table. On a phone it is a small grid: a wide side, the end of the line, and the chevron. -->
<script lang="ts" generics="Row">
  import Icon from './Icon.svelte'
  import type { Column } from './Table.svelte'

  interface Props {
    columns: Column<Row>[]
    row: Row
    rowKey: string
    detailHref?: string
    isStacked: boolean
    isFramed: boolean
    // Its line is then under what stands below it.
    hasBelow: boolean
  }
  let { columns, row, rowKey, detailHref, isStacked, isFramed, hasBelow }: Props = $props()

  const id = $props.id()
  let isOpen = $state(false)

  const hasChevron = $derived(isStacked && !detailHref && columns.some((column) => column.phone === 'more'))

  function isShown(column: Column<Row>) {
    return !isStacked || column.phone !== 'more' || (hasChevron && isOpen)
  }

  // A click anywhere in the row does what the same click on its title link or its chevron does.
  function openFromRow(event: MouseEvent & { currentTarget: HTMLElement }) {
    const isOnControl = (event.target as Element).closest('a, button, input, label, [role="menu"], [role="listbox"]')
    const opener = event.currentTarget.querySelector<HTMLElement>('[data-opens-row]')
    if (isOnControl || event.button === 2 || !opener) return
    const isForNewTab = event.button === 1 || event.ctrlKey || event.metaKey || event.shiftKey
    const isSelectingText = getSelection()?.isCollapsed === false
    // A copy of the event on the link opens a new tab in Chromium only.
    if (isForNewTab && opener instanceof HTMLAnchorElement) window.open(opener.href)
    else if (event.button === 0 && !isSelectingText) opener.click()
  }
</script>

{#snippet content(column: Column<Row>, index: number)}
  {#if !column.text}
    {@render column.cell(row, index)}
  {:else if column.kind === 'name'}
    <code>{column.text(row)}</code>
  {:else}
    {column.text(row)}
  {/if}
{/snippet}

<!-- The keyboard uses the link or the chevron itself. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_redundant_roles -->
<tr
  role="row"
  class={{
    stacked: isStacked,
    framed: isFramed,
    'opens-detail': detailHref,
    'opens-here': hasChevron,
    'has-below': hasBelow,
  }}
  data-row-key={rowKey}
  onclick={openFromRow}
  onauxclick={openFromRow}
>
  {#each columns as column, index (column.title)}
    {#if isShown(column)}
      {const isTitle = $derived(column.phone === 'title')}
      <svelte:element
        this={isTitle ? 'th' : 'td'}
        role={isTitle ? 'rowheader' : 'cell'}
        scope={isTitle ? 'row' : undefined}
        id={isTitle ? id : undefined}
        aria-colindex={index + 1}
        class={['cell', column.kind, column.phone]}
      >
        {#if isStacked && column.phone === 'more'}<span class="more-title">{column.title}</span>{/if}
        <div class="content">
          {#if isTitle && detailHref}
            <a class="quiet" href={detailHref} data-opens-row>{@render content(column, index)}</a>
          {:else}
            {@render content(column, index)}
          {/if}
        </div>
      </svelte:element>
    {/if}
  {/each}
  {#if hasChevron}
    <td role="cell" aria-colindex={columns.length + 1} class="cell chevron">
      <button
        type="button"
        id="{id}-more"
        aria-label="More about"
        aria-labelledby="{id}-more {id}"
        aria-expanded={isOpen}
        data-opens-row
        onclick={() => (isOpen = !isOpen)}
      >
        <Icon name="chevron" />
      </button>
    </td>
  {/if}
</tr>

<style>
  .cell {
    padding: 8px 16px 7px 0;
    border-bottom: 1px solid var(--line);
    font-weight: inherit;
    text-align: left;
    vertical-align: top;
    overflow-wrap: anywhere;
  }

  .cell:last-child {
    padding-right: 0;
  }

  .framed .cell {
    padding-inline: 12px;
  }

  .has-below .cell,
  .framed:last-child .cell {
    border-bottom: 0;
  }

  .number,
  .action {
    text-align: right;
  }

  .number,
  .title-end {
    font-variant-numeric: tabular-nums;
  }

  /* A button in the row is as high as the row, and must not make it higher. */
  .action {
    padding-block: 0;
  }

  /* The gap before it is that of the column at its left. */
  .framed .action {
    padding-left: 0;
  }

  .action .content {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    min-height: calc(1.25rem + 15px);
    margin-bottom: -1px;
  }

  .opens-detail,
  .opens-here {
    cursor: pointer;
  }

  /* Without a frame the fill goes a little beyond the text at both ends. */
  @media (hover: hover) {
    .opens-detail:not(.stacked):hover .cell {
      background: var(--hover);
    }

    .opens-detail:not(.stacked, .framed):hover .cell:first-child {
      box-shadow: -8px 0 var(--hover);
    }

    .opens-detail:not(.stacked, .framed):hover .cell:last-child {
      box-shadow: 8px 0 var(--hover);
    }
  }

  .stacked {
    display: grid;
    grid-template-columns: minmax(0, 1fr) fit-content(60%) auto;
    gap: 2px 12px;
    padding: 8px 0;
    border-bottom: 1px solid var(--line);
  }

  .stacked.has-below {
    border-bottom: 0;
  }

  .stacked .cell {
    grid-column: 1 / -1;
    padding: 0;
    border: 0;
    color: var(--text-secondary);
    font: 400 var(--type-small) var(--font-text);
    text-align: left;
  }

  .stacked .title,
  .stacked .title-end {
    grid-row: 1;
    color: var(--text);
    font: 400 0.875rem / 1.375rem var(--font-text);
  }

  .stacked .title {
    grid-column: 1;
  }

  .stacked .title :global(code) {
    font-size: 1em;
  }

  .stacked :is(.second, .second-end) {
    grid-row: 2;
  }

  .stacked .third {
    grid-row: 3;
  }

  .stacked :is(.title-end, .second-end, .action:not(.more)) {
    grid-column: 2 / -1;
    text-align: right;
  }

  .stacked.opens-here .title-end {
    grid-column: 2;
  }

  /* An action stands at the end of the last line. */
  .stacked .action:not(.more) {
    grid-row: 2;
    align-self: center;
    margin-block: -12px;
  }

  .stacked:has(.third) .action:not(.more) {
    grid-row: 3;
  }

  .stacked .action .content {
    min-height: 0;
    margin-bottom: 0;
  }

  /* A wide table is also stacked on a screen that is no phone. */
  .stacked :global(.only-phone) {
    display: inline;
  }

  .stacked :global(.only-wide) {
    display: none;
  }

  /* Nothing stands above the words to line up with. */
  .stacked :global(.no-mark) {
    display: none;
  }

  /* The start of a line leaves room for what stands at its end. */
  .stacked:has(.second-end) .second,
  .stacked:not(:has(.third)):has(.action:not(.more)) .second,
  .stacked:has(.action:not(.more)) .third {
    grid-column: 1;
  }

  .stacked .more {
    display: flex;
    align-items: center;
    gap: 16px;
    margin-block: 0;
  }

  /* The icon of its button lines up with the values above it. */
  .stacked .action.more .content {
    margin: -8px 0 -8px calc((1rem - var(--control-height)) / 2);
  }

  .more-title {
    flex: 0 0 132px;
  }

  /* Positioned, so that it lies above the area that takes the taps on a button in the line below. */
  .stacked .chevron {
    position: relative;
    grid-area: 1 / 3;
  }

  .chevron button {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 1.375rem;
    margin-right: -4px;
    padding: 0;
    border: 0;
    border-radius: var(--radius-small);
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .chevron button[aria-expanded='true'] {
    transform: rotate(180deg);
  }
</style>
