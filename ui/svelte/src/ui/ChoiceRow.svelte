<!-- A checkbox or a radio button with its words. Checkbox and RadioGroup use it. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import Text from './Text.svelte'
  import type { Content } from './types'

  interface Props {
    id: string
    label: Content
    hint?: Content
    control: Snippet<[{ 'aria-labelledby': string; 'aria-describedby': string | undefined }]>
  }
  let { id, label, hint, control }: Props = $props()
</script>

<label class={{ 'has-hint': hint }}>
  {@render control({ 'aria-labelledby': `${id}-label`, 'aria-describedby': hint ? `${id}-hint` : undefined })}
  <span class="words">
    <span id="{id}-label"><Text content={label} /></span>
    {#if hint}<span id="{id}-hint" class="hint small secondary"><Text content={hint} /></span>{/if}
  </span>
</label>

<style>
  label {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    padding: 4px 0;
    cursor: pointer;
  }

  label :global(input) {
    flex: none;
    width: 1rem;
    height: 1rem;
    /* In the middle of the first line. */
    margin: calc((1lh - 1rem) / 2) 0 0;
    accent-color: var(--text);
    cursor: inherit;
  }

  label:has(:global(:disabled)) {
    color: var(--text-caption);
    cursor: not-allowed;
  }

  .words {
    min-width: 0;
    text-wrap: pretty;
  }

  .hint {
    display: block;
  }

  @media (width < 768px) {
    label {
      padding: 12px 0;
    }

    .has-hint {
      padding: 6px 0;
    }
  }
</style>
