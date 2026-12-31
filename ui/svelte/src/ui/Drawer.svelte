<script lang="ts">
  import type { Snippet } from 'svelte'
  import Button from './Button.svelte'
  import Dialog from './Dialog.svelte'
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
  let isAsking = $state(false)

  function close() {
    if (hasChanges) isAsking = true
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

{#if isAsking}
  <Dialog
    title="Discard your changes to {title}?"
    cancelText="Keep editing"
    onCancel={() => (isAsking = false)}
    action={{ text: 'Discard changes', onChoose: onClose }}
    actionLook="plain"
  />
{/if}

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
