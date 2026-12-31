<script lang="ts">
  import type { Snippet } from 'svelte'
  import Button from './Button.svelte'
  import Mark from './Mark.svelte'
  import Modal from './Modal.svelte'
  import Status from './Status.svelte'
  import Text from './Text.svelte'
  import TextField from './TextField.svelte'
  import type { Action, Content } from './types'

  interface Props {
    // Names the item: "Delete printer.home.example.com?"
    title: string
    kind?: 'warn'
    // Names the effect. Without it there is only the safe button.
    action?: Action
    // For an action that is not the reason why the dialog opened.
    actionLook?: 'plain'
    cancelText?: string
    onCancel: () => void
    // The action waits until this is typed.
    nameToType?: string
    // Why the action was refused.
    error?: Content
    children?: Snippet
  }
  let {
    title,
    kind,
    action,
    actionLook,
    cancelText = 'Cancel',
    onCancel,
    nameToType,
    error,
    children,
  }: Props = $props()

  const id = $props.id()
  let typedName = $state('')
  let buttons: HTMLElement
  const isNameMissing = $derived(nameToType !== undefined && typedName.trim() !== nameToType)
</script>

<!-- The focus starts on the safe button. -->
<Modal
  place="middle"
  titleId={id}
  descriptionId={children && `${id}-body`}
  firstFocus={() => buttons.querySelector('button')}
  onClose={onCancel}
>
  <div class="title">
    {#if kind}<Mark {kind} size={14} />{/if}
    <h2 {id}>{title}</h2>
  </div>
  {#if children}<div id="{id}-body" class="lines secondary">{@render children()}</div>{/if}
  {#if nameToType}
    <TextField label="Type {nameToType} to confirm" isName autocomplete="off" bind:value={typedName} />
  {/if}
  {#if error}
    <p class="small" role="alert"><Status kind="bad"><strong><Text content={error} /></strong></Status></p>
  {/if}
  {#if typeof action?.disabled === 'string'}<p id="{id}-reason" class="small secondary">{action.disabled}</p>{/if}
  <div class="buttons" bind:this={buttons}>
    <Button onclick={onCancel}>{cancelText}</Button>
    {#if action}
      <Button
        look={actionLook ?? 'primary'}
        href={action.href}
        disabled={isNameMissing || !!action.disabled}
        aria-describedby={typeof action.disabled === 'string' ? `${id}-reason` : undefined}
        onclick={action.onChoose}
      >
        {action.text}
      </Button>
    {/if}
  </div>
</Modal>

<style>
  .title {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }

  h2 {
    font: 600 var(--type-overlay-title) var(--font-text);
    overflow-wrap: anywhere;
    text-wrap: balance;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 4px;
  }
</style>
