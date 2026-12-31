<script lang="ts">
  import type { Snippet } from 'svelte'
  import Button from './Button.svelte'
  import { isPhone } from './isPhone'
  import { isInModal } from './modalContext'
  import { setReadOnly } from './readOnly'
  import SaveState from './SaveState.svelte'
  import type { Action, Save } from './types'

  interface Props {
    // Names the effect: "Add list".
    submitText: string
    onSubmit: () => void
    onCancel?: () => void
    cancelText?: string
    // Apart from the others: "Delete list".
    other?: Action
    save?: Save
    // A string is the reason, shown beside the button.
    disabled?: boolean | string
    // What will be saved, in words.
    summary?: Snippet
    // Shows what is set as text, without a way to change it.
    isReadOnly?: boolean
    // Fills its column.
    isWide?: boolean
    children: Snippet
  }
  let {
    submitText,
    onSubmit,
    onCancel,
    cancelText = 'Cancel',
    other,
    save,
    disabled,
    summary,
    isReadOnly,
    isWide,
    children,
  }: Props = $props()

  const id = $props.id()
  let form: HTMLFormElement

  setReadOnly(() => Boolean(isReadOnly))

  const isWaiting = $derived(Boolean(disabled) || save?.kind === 'saving')
  const reason = $derived(typeof disabled === 'string' ? disabled : undefined)

  $effect(() => {
    if (save?.kind !== 'refused') return
    form.querySelector<HTMLElement>('[aria-invalid="true"]:is(input, button), [aria-invalid="true"] input')?.focus()
  })

  function submit(event: SubmitEvent) {
    event.preventDefault()
    if (!isWaiting) onSubmit()
  }

  function submitWithKeys(event: KeyboardEvent) {
    if (event.key !== 'Enter' || !(event.ctrlKey || event.metaKey)) return
    event.preventDefault()
    form.requestSubmit()
  }
</script>

{#snippet otherButton(action: Action)}
  <Button kind={action.kind} href={action.href} disabled={action.disabled} onclick={action.onChoose}>
    {action.text}
  </Button>
{/snippet}

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<form
  novalidate
  class={{ 'in-modal': isInModal(), wide: isWide }}
  onsubmit={submit}
  onkeydown={submitWithKeys}
  bind:this={form}
>
  <svelte:element this={isReadOnly ? 'fieldset' : 'div'} disabled={isReadOnly} class="related">
    {@render children()}
  </svelte:element>
  {#if other && isPhone.current && !isReadOnly}<div class="row">{@render otherButton(other)}</div>{/if}
  <footer hidden={isReadOnly}>
    {#if summary}<div class="small">{@render summary()}</div>{/if}
    <div class="last-row">
      {#if other && !isPhone.current}<div class="row other">{@render otherButton(other)}</div>{/if}
      <div class={['state', { empty: !save && !reason }]}>
        <SaveState {save} />
        {#if reason}<span {id} class="small secondary">{reason}</span>{/if}
      </div>
      <div class="wide-buttons">
        {#if onCancel}<Button onclick={onCancel}>{cancelText}</Button>{/if}
        <Button type="submit" look="primary" disabled={isWaiting} aria-describedby={reason && id}>{submitText}</Button>
      </div>
    </div>
  </footer>
</form>

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: 24px;
    max-width: 560px;
  }

  .wide {
    max-width: none;
  }

  fieldset {
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }

  footer:not([hidden]) {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .last-row {
    padding-top: 16px;
    border-top: 1px solid var(--line-strong);
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: flex-end;
    gap: 8px 12px;
  }

  .other {
    margin-right: auto;
  }

  /* Out of the row, but still there for a screen reader to notice a change. */
  .empty {
    position: absolute;
  }

  /* The buttons stay in sight while a long form is scrolled. */
  .in-modal {
    flex: 1;
  }

  .in-modal footer {
    position: sticky;
    bottom: -24px;
    margin: auto 0 -24px;
    padding: 16px 0 24px;
    border-top: 1px solid var(--line-strong);
    background: var(--overlay);
  }

  /* Its line is above the summary, which the fields scroll under. */
  .in-modal .last-row {
    padding-top: 0;
    border-top: 0;
  }

  @media (width < 768px) {
    footer,
    .in-modal footer {
      position: sticky;
      bottom: 0;
      gap: 12px;
      margin: auto -16px 0;
      padding: 12px 16px;
      border-top: 1px solid var(--line-strong);
      background: var(--page);
    }

    .in-modal footer {
      bottom: -16px;
      margin-bottom: -16px;
      background: var(--overlay);
    }

    .last-row {
      padding-top: 0;
      border-top: 0;
    }

    .state,
    .wide-buttons {
      flex: 1 1 100%;
    }
  }
</style>
