<!--
  One row of Table, and what opens under it. On a narrow screen it is a small grid: a wide side, the end of the line, and
  the chevron.
-->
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
    canOpen: boolean
  }
  let { columns, row, rowKey, detailHref, isStacked, isFramed, canOpen }: Props = $props()

  const id = $props.id()
  let isOpen = $state(false)

  const hasMoreColumns = $derived(isStacked && !detailHref && columns.some((column) => column.phone === 'more'))
  // A row has one button that opens it: the arrow in a cell, or else the chevron at the end of its first line.
  const hasChevron = $derived(hasMoreColumns && !canOpen)
  const arrowColumn = $derived(canOpen ? columns.findLast((column) => column.opened) : undefined)
  const isOpenShown = $derived(isOpen && canOpen)
  // What does not fit in the line is in the drawer or in the opened row. A row without either is wrapped instead.
  const isOneLine = $derived(!isStacked && !isOpenShown && (canOpen || detailHref !== undefined))
  // Each part starts under its column and ends before the next one.
  const openedParts = $derived.by(() => {
    const places = columns.flatMap((column, place) => (column.opened ? [place] : []))
    return places.map((place, index) => ({
      place,
      span: (places[index + 1] ?? columns.length) - place,
      content: columns[place].opened!,
    }))
  })

  function isShown(column: Column<Row>) {
    return !isStacked || column.phone !== 'more' || (hasMoreColumns && isOpen)
  }

  // A click on the words beside the arrow opens the row. A click anywhere else in it does what the same click on its
  // title link or its chevron does.
  function openFromRow(event: MouseEvent & { currentTarget: HTMLElement }) {
    const target = event.target as Element
    const isOnControl = target.closest('a, button, input, label, [role="menu"], [role="listbox"]')
    const isOnArrowWords = target.closest('.with-arrow')
    const opener = event.currentTarget.querySelector<HTMLElement>(isOnArrowWords ? '.arrow' : '[data-opens-row]')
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

{#snippet openButton(look: 'arrow' | 'chevron-button')}
  <button
    type="button"
    class={look}
    id="{id}-more"
    aria-label="More about"
    aria-labelledby="{id}-more {id}"
    aria-expanded={isOpen}
    aria-controls={isOpenShown ? `${id}-opened` : undefined}
    data-opens-row={detailHref ? undefined : ''}
    onclick={() => (isOpen = !isOpen)}
  >
    <Icon name="chevron" size={look === 'arrow' ? 14 : 16} />
  </button>
{/snippet}

<!-- The keyboard uses the link or the chevron itself. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_redundant_roles -->
<tr
  role="row"
  class={{
    stacked: isStacked,
    framed: isFramed,
    'opens-detail': detailHref,
    'opens-here': !detailHref && (hasChevron || canOpen),
    'has-chevron': hasChevron,
    'one-line': isOneLine,
    'is-open': isOpenShown,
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
          {#if column === arrowColumn}
            <span class="with-arrow">
              <span class="words">{@render content(column, index)}</span>
              {@render openButton('arrow')}
            </span>
          {:else if isTitle && detailHref}
            <a class="quiet" href={detailHref} data-opens-row>{@render content(column, index)}</a>
          {:else}
            {@render content(column, index)}
          {/if}
        </div>
      </svelte:element>
    {/if}
  {/each}
  {#if hasChevron}
    <td role="cell" aria-colindex={columns.length + 1} class="cell chevron">{@render openButton('chevron-button')}</td>
  {/if}
</tr>
{#if isOpenShown}
  <!-- svelte-ignore a11y_no_redundant_roles -->
  <tr role="row" id="{id}-opened" class={['opened', { stacked: isStacked, framed: isFramed }]}>
    {#if !isStacked && openedParts[0].place > 0}<td colspan={openedParts[0].place}></td>{/if}
    {#each openedParts as { place, span, content } (place)}
      {#if !isStacked || columns[place].phone !== 'more'}
        <td role="cell" aria-colindex={place + 1} colspan={span}>{@render content(row)}</td>
      {/if}
    {/each}
  </tr>
{/if}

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

  .is-open .cell,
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
    white-space: nowrap;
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

  /* The padding is room for the outline of a link, which would be cut off. */
  .one-line .cell:not(.action) .content {
    overflow: hidden;
    margin: -4px;
    padding: 4px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .one-line .cell .content :global(.status .words) {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  /* Words and arrow are one target, as high as the row. */
  .with-arrow {
    position: relative;
    display: inline-flex;
    align-items: flex-start;
    gap: 2px;
    max-width: calc(100% + 12px);
    margin: -8px -8px -8px -4px;
    padding: 8px 8px 8px 4px;
    vertical-align: top;
    cursor: pointer;
  }

  .words {
    min-width: 0;
  }

  .one-line .words {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .arrow {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 1.25rem;
    padding: 0;
    border: 0;
    border-radius: var(--radius-small);
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .arrow :global(svg) {
    transition: transform 0.12s;
  }

  .opens-detail,
  .opens-here {
    cursor: pointer;
  }

  .opened td {
    padding: 0 16px 12px 0;
    border-bottom: 1px solid var(--line);
    vertical-align: top;
    overflow-wrap: anywhere;
    animation: appear 0.12s;
  }

  .opened td:last-child {
    padding-right: 0;
  }

  .opened.framed td {
    padding-inline: 12px;
  }

  .opened.framed:last-child td {
    border-bottom: 0;
  }

  .opened :global(p) {
    max-width: 560px;
    text-wrap: pretty;
  }

  @keyframes appear {
    from {
      opacity: 0;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .arrow :global(svg) {
      transition: none;
    }

    .opened td {
      animation: none;
    }
  }

  /* Without a frame the fill goes a little beyond the text at both ends. */
  @media (hover: hover) {
    :is(.opens-detail, .opens-here):not(.stacked):hover .cell {
      background: var(--hover);
    }

    /* The words beside the arrow open the row and not its drawer, and look like it. */
    .opens-detail:not(.stacked):hover:has(.with-arrow:hover) .cell {
      background: none;
      box-shadow: none;
    }

    .with-arrow:hover .words {
      text-decoration: underline 1px;
      text-underline-offset: 3px;
    }

    .with-arrow:hover .arrow {
      color: var(--text);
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

  .stacked.is-open {
    border-bottom: 0;
  }

  .stacked.opened {
    display: block;
    padding: 0;
  }

  .stacked.opened td {
    display: block;
    border: 0;
    font: 400 var(--type-small) var(--font-text);
  }

  /* High enough for a finger. */
  .stacked .with-arrow {
    padding-bottom: 18px;
    margin-bottom: -18px;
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

  .stacked.has-chevron .title-end {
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

  .chevron-button {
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

  [aria-expanded='true'] :global(svg) {
    transform: rotate(180deg);
  }
</style>
