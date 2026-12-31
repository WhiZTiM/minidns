<!-- The edge of a drawer, which makes it wider or narrower. A double click brings the usual width back. -->
<script lang="ts">
  import { getDrawerWidth, getWidestDrawer, resetDrawerWidth, resizeDrawer, saveDrawerWidth } from './drawerWidth.svelte'

  let { usual }: { usual: number } = $props()

  const width = $derived(getDrawerWidth(usual))
  // Where on the edge it was taken, so that it does not jump under the pointer.
  let grip: number | undefined

  function take(event: PointerEvent & { currentTarget: HTMLElement }) {
    if (event.button !== 0) return
    // No text is selected on the way.
    event.preventDefault()
    event.currentTarget.setPointerCapture(event.pointerId)
    grip = event.clientX + width
  }

  function drag(event: PointerEvent) {
    if (grip !== undefined) resizeDrawer(grip - event.clientX, usual)
  }

  function letGo() {
    if (grip === undefined) return
    grip = undefined
    saveDrawerWidth()
  }

  function resizeWithKeys(event: KeyboardEvent) {
    const wanted = {
      ArrowLeft: width + 32,
      ArrowRight: width - 32,
      Home: usual,
      End: getWidestDrawer(usual),
    }[event.key]
    if (wanted === undefined) return
    event.preventDefault()
    resizeDrawer(wanted, usual)
    saveDrawerWidth()
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
<div
  class="edge"
  style:right="{width - 16}px"
  role="separator"
  tabindex="0"
  aria-label="Width of the drawer"
  aria-orientation="vertical"
  aria-valuenow={width}
  aria-valuemin={usual}
  aria-valuemax={getWidestDrawer(usual)}
  aria-valuetext="{width} pixels"
  onpointerdown={take}
  onpointermove={drag}
  onpointerup={letGo}
  onpointercancel={letGo}
  ondblclick={resetDrawerWidth}
  onkeydown={resizeWithKeys}
></div>

<style>
  /* It stays in its place when the drawer scrolls. */
  .edge {
    position: fixed;
    top: 0;
    bottom: 0;
    display: flex;
    align-items: center;
    width: 16px;
    padding-left: 6px;
    cursor: ew-resize;
    touch-action: none;
  }

  .edge:focus-visible {
    outline-offset: -2px;
  }

  /* A border, so that forced colours show it. */
  .edge::before {
    content: '';
    height: 32px;
    border-left: 4px solid var(--line-strong);
    border-radius: 2px;
  }

  .edge:active::before {
    border-color: var(--text);
  }

  @media (hover: hover) {
    .edge:hover::before {
      border-color: var(--line-control);
    }
  }
</style>
