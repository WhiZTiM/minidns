<script lang="ts" generics="Value extends string">
  import { Select } from 'bits-ui'
  import Button from './Button.svelte'
  import FieldFrame from './FieldFrame.svelte'
  import FieldValue from './FieldValue.svelte'
  import Icon from './Icon.svelte'
  import './list.css'
  import { readReadOnly } from './readOnly'
  import type { Content } from './types'

  type Props = {
    label: string
    value: Value
    options: { value: Value; text: string; detail?: string }[]
    disabled?: boolean
    name?: string
  } & (
    | { isCompact?: false; isLabelHidden?: boolean; hint?: Content; error?: Content }
    // As wide as its text and without its label, for a choice about a whole page or section.
    | { isCompact: true; isLabelHidden?: undefined; hint?: undefined; error?: undefined }
  )
  let {
    label,
    value = $bindable(),
    options,
    isCompact,
    isLabelHidden,
    disabled,
    hint,
    error,
    name,
  }: Props = $props()

  const id = $props.id()
  const isReadOnly = readReadOnly()
  let trigger = $state<HTMLElement | null>(null)
  const text = $derived(options.find((option) => option.value === value)?.text)
</script>

{#if isReadOnly()}
  <FieldValue {label} {isLabelHidden}>{text}</FieldValue>
{:else}
  <Select.Root
    type="single"
    bind:value={() => value, (chosen) => (value = chosen as Value)}
    items={options.map((option) => ({ value: option.value, label: option.text }))}
    {disabled}
    {name}
  >
    {#if isCompact}
      <Select.Trigger {id} bind:ref={trigger}>
        {#snippet child({ props })}
          <!-- Its name is its label, and its text is read as its value. -->
          <Button {...props} {disabled} role="combobox" aria-label={label}>
            <span class="text">{text}</span><Icon name="chevron" size={14} />
          </Button>
        {/snippet}
      </Select.Trigger>
    {:else}
      <FieldFrame {id} {label} {isLabelHidden} {hint} {error}>
        {#snippet control(frameAttributes)}
          <Select.Trigger {id} bind:ref={trigger}>
            {#snippet child({ props })}
              <button {...props} {...frameAttributes} type="button" role="combobox" class="field">
                <span class="text">{text}</span><Icon name="chevron" size={14} />
              </button>
            {/snippet}
          </Select.Trigger>
        {/snippet}
      </FieldFrame>
    {/if}

    <Select.Content strategy="fixed" sideOffset={6} collisionPadding={8} align="start" aria-label={label}>
      {#snippet child({ props, wrapperProps, open })}
        {#if open}
          <div {...wrapperProps}>
            <div {...props} class="list options">
              {#each options as option (option.value)}
                <Select.Item value={option.value} label={option.text}>
                  {#snippet child({ props, selected })}
                    <div {...props} class={['list-item', { selected }]}>
                      <span>{option.text}</span>
                      {#if option.detail}<span class="list-detail">{option.detail}</span>{/if}
                      <span class="check">{#if selected}<Icon name="check" size={14} />{/if}</span>
                    </div>
                  {/snippet}
                </Select.Item>
              {/each}
            </div>
          </div>
        {/if}
      {/snippet}
    </Select.Content>
  </Select.Root>
{/if}

<style>
  .field {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    text-align: left;
    cursor: pointer;
  }

  .text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .field:disabled {
    cursor: not-allowed;
  }

  .options {
    min-width: max(200px, var(--bits-floating-anchor-width));
  }

  .selected {
    font-weight: 600;
  }

  .check {
    flex: none;
    width: 14px;
    height: 14px;
    margin-left: auto;
  }

  .list-detail + .check {
    margin-left: 0;
  }
</style>
