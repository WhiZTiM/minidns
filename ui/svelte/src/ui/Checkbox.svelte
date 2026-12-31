<script lang="ts">
  import ChoiceRow from './ChoiceRow.svelte'
  import FieldValue from './FieldValue.svelte'
  import { readReadOnly } from './readOnly'
  import type { Content, InputAttributes } from './types'

  type Props = { label: Content; checked: boolean; hint?: Content } & InputAttributes
  let { label, checked = $bindable(), hint, ...attributes }: Props = $props()

  const id = $props.id()
  const isReadOnly = readReadOnly()
</script>

{#if isReadOnly()}
  <FieldValue {label}>{checked ? 'Yes' : 'No'}</FieldValue>
{:else}
  <ChoiceRow {id} {label} {hint}>
    {#snippet control(rowAttributes)}
      <input type="checkbox" {...attributes} {...rowAttributes} bind:checked />
    {/snippet}
  </ChoiceRow>
{/if}
