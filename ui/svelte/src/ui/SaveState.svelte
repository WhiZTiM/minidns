<!-- How saving is going, beside the button. It is always there, so that a change is announced. -->
<script lang="ts">
  import Status from './Status.svelte'
  import type { Save } from './types'

  let { save }: { save?: Save } = $props()

  const usualTexts: Record<Save['kind'], string> = {
    changed: 'Not saved yet',
    saving: 'Saving…',
    saved: 'Saved',
    behind: 'Saved, but not on every node yet.',
    refused: 'Not saved. What you typed is kept.',
  }

  const text = $derived(save && (save.text ?? usualTexts[save.kind]))
</script>

<span role="status" class="small">
  {#if save?.kind === 'saved'}<Status kind="ok">{text}</Status>
  {:else if save?.kind === 'behind'}<Status kind="warn">{text}</Status>
  {:else if save?.kind === 'refused'}<Status kind="bad"><strong>{text}</strong></Status>
  {:else if save}<span class="secondary">{text}</span>{/if}
</span>
