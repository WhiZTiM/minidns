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
    // Closing asks first.
    hasChanges?: boolean
    onClose: () => void
    children: Snippet
  }
  let { title, isName, kicker, hasChanges, onClose, children }: Props = $props()

  const id = $props.id()

  // LeaveDialog asks, also when the drawer is left with Back or a link.
  askBeforeLeaving(() => hasChanges && title)

  function close() {
    if (hasChanges) leave(onClose)
    else onClose()
  }
</script>

<Modal place="side" titleId={id} onClose={close}>
  <header>
    <div>
      {#if kicker}<p class="small caption">{kicker}</p>{/if}
      <h2 {id} class={{ name: isName }}>{title}</h2>
    </div>
    <Button icon="close" look="borderless" aria-label="Close" onclick={close} />
  </header>
  {@render children()}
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
</style>
