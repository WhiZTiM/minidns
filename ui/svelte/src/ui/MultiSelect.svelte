<!-- Some or all of a few things, for a choice about a whole page. As wide as its text, like a compact Select. -->
<script lang="ts">
  import { Select } from 'bits-ui'
  import Button from './Button.svelte'
  import Icon from './Icon.svelte'
  import './list.css'

  interface Props {
    label: string
    // What there are many of: "nodes".
    unit: string
    // Empty for all of them, so that there is always something to show.
    value: string[]
    options: string[]
  }
  let { label, unit, value = $bindable(), options }: Props = $props()

  // No option can have this name.
  const all = '\n'

  const text = $derived.by(() => {
    if (value.length === 0) return `All ${unit}`
    return value.length <= 2 ? value.join(', ') : `${value.length} of ${options.length} ${unit}`
  })

  function choose(chosen: string[]) {
    const isAllChosen = chosen.includes(all) && value.length > 0
    const names = options.filter((option) => chosen.includes(option))
    value = isAllChosen || names.length === options.length ? [] : names
  }
</script>

{#snippet item(value: string, text: string)}
  <Select.Item {value} label={text}>
    {#snippet child({ props, selected })}
      <div {...props} class="list-item">
        <span class={{ box: true, selected }}>{#if selected}<Icon name="check" size={12} />{/if}</span>
        {text}
      </div>
    {/snippet}
  </Select.Item>
{/snippet}

<Select.Root type="multiple" bind:value={() => (value.length > 0 ? value : [all]), choose}>
  <Select.Trigger>
    {#snippet child({ props })}
      <!-- Its name is its label, and its text is read as its value. -->
      <Button {...props} role="combobox" aria-label={label}>
        <span class="text">{text}</span><Icon name="chevron" size={14} />
      </Button>
    {/snippet}
  </Select.Trigger>
  <Select.Content strategy="fixed" sideOffset={6} collisionPadding={8} align="start" aria-label={label}>
    {#snippet child({ props, wrapperProps, open })}
      {#if open}
        <div {...wrapperProps}>
          <div {...props} class="list options">
            {@render item(all, `All ${unit}`)}
            {#each options as option (option)}{@render item(option, option)}{/each}
          </div>
        </div>
      {/if}
    {/snippet}
  </Select.Content>
</Select.Root>

<style>
  .text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .options {
    min-width: max(200px, var(--bits-floating-anchor-width));
  }

  .box {
    display: grid;
    flex: none;
    place-items: center;
    width: 16px;
    height: 16px;
    border: 1px solid var(--line-control);
    border-radius: 3px;
  }

  .selected {
    border-color: var(--text);
    background: var(--text);
    color: var(--page);
  }
</style>
