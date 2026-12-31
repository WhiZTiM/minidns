<script lang="ts">
  import type { Snippet } from 'svelte'
  import { askBeforeLeaving, leave } from '../routing.svelte'
  import Button from './Button.svelte'
  import Modal from './Modal.svelte'

  interface Props {
    title: string
    isName?: boolean
    // The small line above the title: "Blocklist".
    kicker?: string
    // 720 px instead of 480, for what does not fit in that.
    isWide?: boolean
    // Closing asks first.
    hasChanges?: boolean
    onClose: () => void
    // The buttons at the bottom of a drawer without a form. A Form has its own.
    lastRow?: Snippet
    children: Snippet
  }
  let { title, isName, kicker, isWide, hasChanges, onClose, lastRow, children }: Props = $props()

  const id = $props.id()

  // LeaveDialog asks, also when the drawer is left with Back or a link.
  // Only an item has a kicker. The title of a drawer that adds one is no name of what was changed.
  askBeforeLeaving(() => hasChanges && (kicker ? title : true))

  function close() {
    if (hasChanges) leave(onClose)
    else onClose()
  }
</script>

<Modal place="side" {isWide} titleId={id} onClose={close}>
  <header>
    <div>
      {#if kicker}<p class="small caption">{kicker}</p>{/if}
      <h2 {id} class={{ name: isName }}>{title}</h2>
    </div>
    <Button icon="close" look="borderless" aria-label="Close" onclick={close} />
  </header>
  {@render children()}
  {#if lastRow}<footer class="wide-buttons">{@render lastRow()}</footer>{/if}
</Modal>

<style>
  header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
  }

  header > div {
    min-width: 0;
  }

  h2 {
    margin-top: 2px;
    font: 600 var(--type-overlay-title) var(--font-text);
    overflow-wrap: anywhere;
  }

  h2:only-child {
    margin-top: 5px;
  }

  .name {
    font-family: var(--font-names);
  }

  /* As the last row of a form in a drawer. */
  footer {
    position: sticky;
    bottom: -24px;
    justify-content: space-between;
    margin: auto 0 -24px;
    padding: 16px 0 24px;
    border-top: 1px solid var(--line-strong);
    background: var(--overlay);
  }

  @media (width < 768px) {
    footer {
      bottom: -16px;
      margin: auto -16px -16px;
      padding: 12px 16px;
    }
  }
</style>
