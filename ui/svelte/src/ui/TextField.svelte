<script lang="ts">
  import FieldFrame from './FieldFrame.svelte'
  import FieldValue from './FieldValue.svelte'
  import Icon from './Icon.svelte'
  import { readReadOnly } from './readOnly'
  import type { Content, InputAttributes } from './types'

  type Props = {
    label: string
    value: string
    type?: 'text' | 'password' | 'search' | 'url' | 'email'
    isName?: boolean
    isLabelHidden?: boolean
    hint?: Content
    error?: Content
  } & InputAttributes
  let {
    label,
    value = $bindable(),
    type = 'text',
    isName,
    isLabelHidden,
    hint,
    error,
    ...attributes
  }: Props = $props()

  const id = $props.id()
  const isReadOnly = readReadOnly()
  let isPasswordShown = $state(false)
</script>

{#if isReadOnly()}
  {#if type !== 'password'}
    <FieldValue {label} {isLabelHidden}>
      {#if !value}<span class="caption">None</span>{:else if isName}<code>{value}</code>{:else}{value}{/if}
    </FieldValue>
  {/if}
{:else}
  <FieldFrame {id} {label} {isLabelHidden} {hint} {error}>
    {#snippet control(frameAttributes)}
      {#if type === 'search'}<span class="icon"><Icon name="search" /></span>{/if}
      <input
        autocapitalize={isName ? 'none' : undefined}
        autocorrect={isName ? 'off' : undefined}
        spellcheck={isName ? false : undefined}
        {...attributes}
        {...frameAttributes}
        type={isPasswordShown ? 'text' : type}
        class={{ name: isName }}
        bind:value
      />
      {#if type === 'password'}
        <button type="button" aria-pressed={isPasswordShown} onclick={() => (isPasswordShown = !isPasswordShown)}>
          Show
        </button>
      {/if}
    {/snippet}
  </FieldFrame>
{/if}

<style>
  .icon {
    display: flex;
    padding-left: 10px;
    color: var(--text-caption);
  }

  @media (width < 768px) {
    .icon {
      padding-left: 12px;
    }
  }

  input::-webkit-search-cancel-button {
    display: none;
  }

  button {
    align-self: stretch;
    padding: 0 12px;
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    font: 400 var(--type-small) var(--font-text);
    cursor: pointer;
  }

  button[aria-pressed='true'] {
    font-weight: 600;
  }
</style>
