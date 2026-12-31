<script lang="ts" generics="Value extends string">
  import ChoiceRow from './ChoiceRow.svelte'
  import FieldNotes, { describeField } from './FieldNotes.svelte'
  import FieldValue from './FieldValue.svelte'
  import { readReadOnly } from './readOnly'
  import Text from './Text.svelte'
  import type { Content } from './types'

  interface Props {
    label: string
    // An empty string while nothing is chosen.
    value: Value | ''
    options: { value: Value; text: Content; hint?: Content }[]
    // Where a heading above says it already.
    isLabelHidden?: boolean
    hint?: Content
    error?: Content
  }
  let { label, value = $bindable(), options, isLabelHidden, hint, error }: Props = $props()

  const id = $props.id()
  const isReadOnly = readReadOnly()
  const chosen = $derived(options.find((option) => option.value === value))
</script>

{#if isReadOnly()}
  <FieldValue {label} {isLabelHidden}>
    {#if chosen}<Text content={chosen.text} />{:else}<span class="caption">None</span>{/if}
  </FieldValue>
{:else}
  <div
    role="radiogroup"
    aria-labelledby="{id}-label"
    aria-describedby={describeField(id, error, hint)}
    aria-invalid={error ? true : undefined}
  >
    <span id="{id}-label" class={isLabelHidden ? 'visually-hidden' : 'label'}>{label}</span>
    <div>
      {#each options as option (option.value)}
        <ChoiceRow id="{id}-{option.value}" label={option.text} hint={option.hint}>
          {#snippet control(rowAttributes)}
            <input type="radio" name={id} value={option.value} {...rowAttributes} bind:group={value} />
          {/snippet}
        </ChoiceRow>
      {/each}
    </div>
    <FieldNotes {id} {error} {hint} />
  </div>
{/if}

<style>
  [role='radiogroup'] {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .label {
    font: 600 var(--type-small) var(--font-text);
  }

  /* The rows have a space of their own. */
  .label + div {
    margin-top: -4px;
  }

  @media (width < 768px) {
    .label + div {
      margin-top: -8px;
    }
  }
</style>
