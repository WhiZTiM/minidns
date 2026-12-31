<script lang="ts">
  import Button from './Button.svelte'
  import { focusPageTitle } from './focus'
  import Text from './Text.svelte'
  import { toasts } from './showToast.svelte'

  // One with "Undo" stays, because not everybody is fast enough for a time limit.
  $effect(() => {
    if (!toasts.shown || toasts.shown.onUndo) return
    const timer = setTimeout(close, 8000)
    return () => clearTimeout(timer)
  })

  function close() {
    toasts.shown = undefined
  }

  function undo() {
    const onUndo = toasts.shown?.onUndo
    // First, because undoing may show a toast of its own.
    dismiss()
    onUndo?.()
  }

  function dismiss() {
    close()
    focusPageTitle()
  }
</script>

<div class="place">
  <div role="status">
    {#if toasts.shown}
      <div class="toast">
        <span><Text content={toasts.shown.text} /></span>
        {#if toasts.shown.onUndo}
          <Button look="link" onclick={undo}>Undo</Button>
          <Button icon="close" look="borderless" aria-label="Close" onclick={dismiss} />
        {/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .place {
    position: fixed;
    bottom: 24px;
    /* At the left of the page. */
    left: calc(var(--sidebar-width) + max(24px, (100% - var(--sidebar-width) - var(--content-width)) / 2));
    z-index: var(--layer-toast);
    max-width: 560px;
    --toast: var(--text);
    --toast-text: var(--page);
  }

  /* Text and background are swapped, for the buttons too. */
  .toast {
    --text: var(--toast-text);
    --line-control: var(--toast-text);
    --focus: var(--toast-text);
    --hover: color-mix(in srgb, var(--toast-text) 16%, transparent);
    --line-strong: color-mix(in srgb, var(--toast-text) 28%, transparent);

    display: flex;
    align-items: center;
    gap: 16px;
    min-height: 40px;
    padding: 1px 1px 1px 13px;
    /* Seen only in forced colours, which take the background away. */
    border: 1px solid transparent;
    border-radius: var(--radius-control);
    background: var(--toast);
    color: var(--toast-text);
  }

  .toast > :first-child {
    flex: 1;
    padding: 8px 12px 8px 0;
    overflow-wrap: anywhere;
  }

  /* Above the search field of the shell. */
  @media (width < 768px) {
    .place {
      right: 16px;
      bottom: calc(var(--control-height) + 37px);
      left: 16px;
    }
  }
</style>
