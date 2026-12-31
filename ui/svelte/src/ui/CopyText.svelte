<script lang="ts">
  import { copyFrom } from './copyFrom'
  import Icon from './Icon.svelte'

  interface Props {
    label: string
    text: string
    isLabelHidden?: boolean
  }
  let { label, text, isLabelHidden }: Props = $props()

  const id = $props.id()
  let code: HTMLElement
  let result = $state<'Copied' | 'Selected. Copy it with the keyboard.'>()

  $effect(() => {
    if (result !== 'Copied') return
    const timer = setTimeout(() => (result = undefined), 2000)
    return () => clearTimeout(timer)
  })

  async function copy() {
    result = (await copyFrom(code)) ? 'Copied' : 'Selected. Copy it with the keyboard.'
  }
</script>

<div class="copy-text">
  <span {id} class={isLabelHidden ? 'visually-hidden' : 'label'}>{label}</span>
  <div class="frame">
    <code bind:this={code}>{text}</code>
    <button type="button" id="{id}-copy" aria-label="Copy" aria-labelledby="{id}-copy {id}" onclick={copy}>
      <Icon name={result === 'Copied' ? 'check' : 'copy'} />
    </button>
  </div>
  <p role="status" class={result === 'Copied' ? 'visually-hidden' : 'small secondary'}>{result}</p>
</div>

<style>
  .copy-text {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .label {
    font: 600 var(--type-small) var(--font-text);
  }

  .frame {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    border: 1px solid var(--line-strong);
    border-radius: var(--radius-control);
  }

  code {
    min-width: 0;
    padding: calc((var(--control-height) - 1.25rem) / 2 - 1px) 0 calc((var(--control-height) - 1.25rem) / 2 - 1px) 10px;
    font: 400 var(--type-small) var(--font-names);
    line-height: 1.25rem;
  }

  button {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    width: calc(var(--control-height) - 2px);
    height: calc(var(--control-height) - 2px);
    padding: 0;
    border: 0;
    border-radius: var(--radius-control);
    background: transparent;
    cursor: pointer;
  }

  @media (hover: hover) {
    button:hover {
      background: var(--hover);
    }
  }

  button:active {
    background: var(--line-strong);
  }

  /* Out of the column, but still there for a screen reader to notice a change. */
  p:empty {
    position: absolute;
  }
</style>
