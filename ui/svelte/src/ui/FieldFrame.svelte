<!-- What every field has around its control: the label, the border, the error and the hint. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import FieldNotes, { describeField } from './FieldNotes.svelte'
  import type { Content } from './types'

  interface ControlAttributes {
    id: string
    'aria-invalid': true | undefined
    'aria-describedby': string | undefined
  }

  interface Props {
    id: string
    label: string
    isLabelHidden?: boolean
    hint?: Content
    error?: Content
    border?: HTMLElement | null
    control: Snippet<[ControlAttributes]>
  }
  let { id, label, isLabelHidden, hint, error, border = $bindable(null), control }: Props = $props()

  const attributes = $derived({
    id,
    'aria-invalid': error ? (true as const) : undefined,
    'aria-describedby': describeField(id, error, hint),
  })
</script>

<div class="frame">
  <label for={id} id="{id}-label" class={isLabelHidden ? 'visually-hidden' : 'label'}>{label}</label>
  <div class={['border', { wrong: error }]} bind:this={border}>
    {@render control(attributes)}
  </div>
  <FieldNotes {id} {error} {hint} />
</div>

<style>
  .frame {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
  }

  .label {
    align-self: flex-start;
    font: 600 var(--type-small) var(--font-text);
  }

  .border {
    display: flex;
    align-items: center;
    min-height: var(--control-height);
    border: 1px solid var(--line-control);
    border-radius: var(--radius-control);
  }

  /* The second pixel is a shadow, so that the text does not move. */
  .wrong {
    border-color: var(--text);
    box-shadow: inset 0 0 0 1px var(--text);
  }

  .border:has(:global(:is(input, textarea, [role='combobox']):focus-visible)) {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }

  .border:has(:global(:disabled)) {
    border-color: var(--line-strong);
    color: var(--text-caption);
  }

  /* The control fills the frame and has no look of its own. :where leaves room for a field with chips. */
  .border :global(:where(input, textarea, [role='combobox'])) {
    flex: 1;
    align-self: stretch;
    min-width: 0;
    padding: 0 10px;
    border: 0;
    outline: 0;
    background: transparent;
    font: 400 var(--type-control) var(--font-text);
  }

  .border :global(input.name) {
    font-family: var(--font-names);
  }

  .border :global(input::placeholder) {
    color: var(--text-caption);
    opacity: 1;
  }
</style>
