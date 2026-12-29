<script lang="ts" generics="Value extends string">
  import Icon from './Icon.svelte'

  interface Props {
    label: string
    value: Value
    options: { value: Value; text: string }[]
    isStrong?: boolean
  }
  let { label, value = $bindable(), options, isStrong = false }: Props = $props()

  const shownText = $derived(options.find((option) => option.value === value)?.text)
</script>

<!-- The native select is invisible and lies over its own text, so that the field is as wide as the chosen text. -->
<div class={['button', 'field', { strong: isStrong }]}>
  <span aria-hidden="true">{shownText}</span>
  <Icon name="chevron" size={14} />
  <select aria-label={label} bind:value>
    {#each options as option (option.value)}
      <option value={option.value}>{option.text}</option>
    {/each}
  </select>
</div>

<style>
  .field {
    position: relative;
  }

  .field:focus-within {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }

  .strong {
    font-weight: 600;
  }

  select {
    position: absolute;
    inset: 0;
    width: 100%;
    opacity: 0;
    cursor: pointer;
  }

  option {
    background: var(--over);
    color: var(--ink);
  }

  @media (width < 768px) {
    .field {
      flex: 1 1 0;
    }
  }
</style>
