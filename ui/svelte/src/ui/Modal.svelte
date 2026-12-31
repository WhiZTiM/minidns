<!-- A layer over the page that keeps the focus. It is open while it exists. -->
<script lang="ts">
  import { Dialog } from 'bits-ui'
  import type { Snippet } from 'svelte'
  import DrawerEdge from './DrawerEdge.svelte'
  import { getDrawerWidth } from './drawerWidth.svelte'
  import { focusPageTitle } from './focus'
  import { isPhone } from './isPhone'
  import { markModal } from './modalContext'

  interface Props {
    // 'side' is a drawer, 'middle' a question that has to be answered, 'screen' the menu of a phone.
    place: 'side' | 'middle' | 'screen'
    // Only for 'side': 720 px instead of 480, if nobody chose more.
    isWide?: boolean
    titleId: string
    descriptionId?: string
    // What gets the focus first, if not the first control.
    firstFocus?: () => HTMLElement | null | undefined
    onClose: () => void
    children: Snippet
  }
  let { place, isWide, titleId, descriptionId, firstFocus, onClose, children }: Props = $props()

  const usualWidth = $derived(isWide ? 720 : 480)
  const canResize = $derived(place === 'side' && !isPhone.current)

  const opener = document.activeElement
  let row: HTMLElement | null = null
  markModal()

  function focusFirst(event: Event) {
    if (place === 'side') row = findRow()
    const first = firstFocus?.()
    if (!first) return
    event.preventDefault()
    first.focus()
  }

  // The link of the row that has the address of the drawer.
  function findRow() {
    const address = CSS.escape(location.pathname + location.search)
    return document.querySelector<HTMLElement>(`[data-opens-row][href="${address}"]`)
  }

  // The opener may be gone, and Safari does not focus what is clicked. A drawer then has its row, also after a reload.
  // After a link in the menu of a phone the title of the new page has the focus already.
  function returnFocus(event: Event) {
    event.preventDefault()
    setTimeout(() => {
      if (document.activeElement?.matches('h1')) return
      const isOpenerThere = opener instanceof HTMLElement && opener !== document.body && opener.isConnected
      if (isOpenerThere) opener.focus()
      else if (document.activeElement !== document.body) return
      else if (row?.isConnected) row.focus()
      // A drawer around a dialog that closes with it goes first.
      else setTimeout(() => document.activeElement === document.body && focusPageTitle())
    })
  }
</script>

<Dialog.Root bind:open={() => true, () => onClose()}>
  <Dialog.Overlay>
    {#snippet child({ props })}<div {...props} class="scrim"></div>{/snippet}
  </Dialog.Overlay>
  <Dialog.Content
    interactOutsideBehavior={place === 'side' ? 'close' : 'ignore'}
    onOpenAutoFocus={focusFirst}
    onCloseAutoFocus={returnFocus}
  >
    {#snippet child({ props })}
      <div
        {...props}
        role={place === 'middle' ? 'alertdialog' : 'dialog'}
        aria-labelledby={titleId}
        aria-describedby={descriptionId}
        class={place}
        style:width={canResize ? `${getDrawerWidth(usualWidth)}px` : undefined}
      >
        {@render children()}
        <!-- Last, so that the first control gets the focus. -->
        {#if canResize}<DrawerEdge usual={usualWidth} />{/if}
      </div>
    {/snippet}
  </Dialog.Content>
</Dialog.Root>

<style>
  .scrim {
    position: fixed;
    inset: 0;
    z-index: var(--layer-modal);
    background: var(--scrim);
  }

  .side,
  .middle,
  .screen {
    position: fixed;
    z-index: var(--layer-modal);
    display: flex;
    flex-direction: column;
    overflow-y: auto;
    outline: 0;
    background: var(--overlay);
    color: var(--text);
  }

  .side {
    inset: 0 0 0 auto;
    gap: 24px;
    width: 100%;
    max-width: 100vw;
    padding: 20px 24px 24px;
    /* So that the last row of a form does not cover the field that has the focus. */
    scroll-padding-bottom: 6rem;
    border-left: 1px solid var(--line-strong);
  }

  .middle {
    inset: min(120px, 15vh) 16px auto;
    gap: 16px;
    width: min(440px, 100vw - 32px);
    max-height: 80vh;
    margin: 0 auto;
    padding: 24px;
    border: 1px solid var(--line-strong);
    border-radius: var(--radius-surface);
  }

  .screen {
    inset: 0;
    background: var(--page);
  }

  /* An open list inside is placed with position: fixed, so nothing here may keep a transform. */
  @media (prefers-reduced-motion: no-preference) {
    .scrim {
      animation: appear 160ms ease-out;
    }

    .side {
      animation: slide-in 160ms ease-out;
    }
  }

  @keyframes appear {
    from {
      opacity: 0;
    }
  }

  @keyframes slide-in {
    from {
      transform: translateX(16px);
      opacity: 0;
    }
  }

  @media (width < 768px) {
    .side {
      padding: 16px;
      border-left: 0;
    }
  }
</style>
