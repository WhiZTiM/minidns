<script lang="ts" module>
  export interface Suggestion {
    id: string
    text: string
    // In monospace after the text.
    name?: string
    // At the end of the line.
    detail?: string
  }

  export interface SuggestionGroup {
    title: string
    suggestions: Suggestion[]
  }

  export interface Chip {
    id: string
    text: string
    isName?: boolean
  }
</script>

<script lang="ts">
  import { Combobox } from 'bits-ui'
  import Button from './Button.svelte'
  import FieldFrame from './FieldFrame.svelte'
  import FieldValue from './FieldValue.svelte'
  import Icon from './Icon.svelte'
  import './list.css'
  import { readReadOnly } from './readOnly'
  import type { Content, InputAttributes } from './types'

  type Props = {
    label: string
    // What is typed. The page decides what to suggest for it.
    text: string
    groups: SuggestionGroup[]
    onChoose: (id: string) => void
    icon?: 'search'
    isName?: boolean
    isLabelHidden?: boolean
    hint?: Content
    error?: Content
  } & (
    | { chips: Chip[]; onRemove: (id: string) => void; onClear?: () => void }
    | { chips?: undefined; onRemove?: never; onClear?: never }
  ) &
    Omit<InputAttributes, 'defaultValue' | 'onclick' | 'onkeydown'>
  let {
    label,
    text = $bindable(),
    groups,
    onChoose,
    icon,
    isName,
    isLabelHidden,
    hint,
    error,
    chips,
    onRemove,
    onClear,
    ...attributes
  }: Props = $props()

  const id = $props.id()
  const isReadOnly = readReadOnly()
  let isOpen = $state(false)
  let border = $state<HTMLElement | null>(null)
  let input = $state<HTMLElement | null>(null)
  let announcement = $state('')

  export function focus() {
    input?.focus()
  }

  // The space around the chips and the input belongs to the field too.
  function focusFromEdge(event: MouseEvent) {
    if (event.target !== event.currentTarget) return
    event.preventDefault()
    focus()
  }

  function choose(chosenId: string) {
    const chosen = groups.flatMap((group) => group.suggestions).find((suggestion) => suggestion.id === chosenId)
    // The page still needs the text to know what the id stands for.
    onChoose(chosenId)
    // Left open, a second Enter would choose the next entry.
    isOpen = false
    if (!chips) return
    text = ''
    announcement = `Added ${chosen?.name ?? chosen?.text}`
  }

  function remove(chip: Chip) {
    onRemove?.(chip.id)
    announcement = `Removed ${chip.text}`
    focus()
  }

  function clear() {
    onClear?.()
    announcement = 'Removed all'
    focus()
  }

  function removeLastChip(event: KeyboardEvent) {
    const last = chips?.at(-1)
    // Holding the key down clears the text and stops there.
    if (event.key === 'Backspace' && !event.repeat && text === '' && last) remove(last)
  }
</script>

{#if isReadOnly()}
  <FieldValue {label} {isLabelHidden}>
    {#each chips ?? [] as chip, index (chip.id)}
      {index > 0 ? ', ' : ''}{#if chip.isName}<code>{chip.text}</code>{:else}{chip.text}{/if}
    {:else}{text}{/each}
  </FieldValue>
{:else}
  <!-- We keep what is chosen, so Bits UI never has a value of its own. It would write its label into the field. -->
  <Combobox.Root
    type="multiple"
    bind:value={() => [], ([chosenId]) => chosenId && choose(chosenId)}
    bind:open={isOpen}
    inputValue={text}
  >
    <FieldFrame {id} {label} {isLabelHidden} {hint} {error} bind:border>
      {#snippet control(frameAttributes)}
        {#if icon}<span class="icon"><Icon name={icon} /></span>{/if}
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="values" onmousedown={focusFromEdge}>
          {#each chips as chip (chip.id)}
            <span class="chip">
              {#if chip.isName}<code>{chip.text}</code>{:else}<span>{chip.text}</span>{/if}
              <button
                type="button"
                aria-label="Remove {chip.text}"
                disabled={attributes.disabled}
                onclick={() => remove(chip)}
              >
                <Icon name="close" size={10} />
              </button>
            </span>
          {/each}
          <!-- Bits UI adds its own handlers to those that it gets here. -->
          <Combobox.Input
            {...attributes}
            {id}
            bind:ref={input}
            onclick={() => (isOpen = true)}
            onkeydown={removeLastChip}
          >
            {#snippet child({ props })}
              <!-- The list does not open on focus, or it would open again when a dialog above it closes. -->
              <input
                autocapitalize="none"
                autocorrect="off"
                spellcheck={false}
                {...props}
                {...frameAttributes}
                class={{ name: isName }}
                bind:value={
                  () => text,
                  (typed) => {
                    text = typed
                    isOpen = true
                  }
                }
              />
            {/snippet}
          </Combobox.Input>
        </div>
        {#if onClear && chips?.length && !attributes.disabled}
          <span class="clear"><Button look="link" onclick={clear}>Clear</Button></span>
        {/if}
      {/snippet}
    </FieldFrame>

    <Combobox.Content customAnchor={border} strategy="fixed" sideOffset={6} collisionPadding={8} align="start">
      {#snippet child({ props, wrapperProps, open })}
        {#if open && groups.length > 0}
          <div {...wrapperProps}>
            <div {...props} class="list suggestions">
              {#each groups as group (group.title)}
                <Combobox.Group>
                  <Combobox.GroupHeading>
                    {#snippet child({ props })}<div {...props} class="list-heading">{group.title}</div>{/snippet}
                  </Combobox.GroupHeading>
                  {#each group.suggestions as suggestion (suggestion.id)}
                    <Combobox.Item value={suggestion.id} label={suggestion.text}>
                      {#snippet child({ props })}
                        <div {...props} class="list-item">
                          <span>{suggestion.text} {#if suggestion.name}<code>{suggestion.name}</code>{/if}</span>
                          {#if suggestion.detail}<span class="list-detail">{suggestion.detail}</span>{/if}
                        </div>
                      {/snippet}
                    </Combobox.Item>
                  {/each}
                </Combobox.Group>
              {/each}
            </div>
          </div>
        {/if}
      {/snippet}
    </Combobox.Content>
  </Combobox.Root>
  <div class="visually-hidden" role="status">{announcement}</div>
{/if}

<style>
  /* They stay on the first line when the chips need several. */
  .icon,
  .clear {
    align-self: flex-start;
    display: flex;
    align-items: center;
    height: calc(var(--control-height) - 2px);
  }

  .icon {
    padding-left: 12px;
    color: var(--text-caption);
  }

  .values {
    flex: 1;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    min-width: 0;
    /* One line of chips is as high as any other field, with its border. */
    padding: calc((var(--control-height) - 1.5rem) / 2 - 1px) 6px;
  }

  .values input {
    flex: 1 1 120px;
    height: 1.5rem;
    padding: 0 4px;
  }

  .chip {
    display: inline-flex;
    align-items: center;
    max-width: 100%;
    height: 1.5rem;
    padding: 0 1px 0 8px;
    border: 1px solid var(--line-strong);
    border-radius: var(--radius-small);
    font: 400 var(--type-small) var(--font-text);
    white-space: nowrap;
  }

  .chip > :first-child {
    line-height: inherit;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .chip button {
    position: relative;
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    margin-left: 2px;
    padding: 0;
    border: 0;
    border-radius: var(--radius-small);
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .chip button:focus-visible {
    outline-offset: -2px;
  }

  .chip button::after {
    content: '';
    position: absolute;
    inset: -2px;
  }

  @media (hover: hover) {
    .chip button:hover {
      background: var(--hover);
      color: var(--text);
    }
  }

  .clear {
    padding: 0 12px 0 6px;
  }

  .suggestions {
    width: 360px;
  }

  @media (width < 768px) {
    .suggestions {
      width: var(--bits-floating-anchor-width);
    }
  }
</style>
