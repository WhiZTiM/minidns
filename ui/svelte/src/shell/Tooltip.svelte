<!-- The words of an icon in the collapsed sidebar, beside it and over the page. -->
<script lang="ts">
  import { Tooltip } from 'bits-ui'
  import type { Snippet } from 'svelte'

  interface Props {
    text: string
    // While the words are on the page anyway.
    isOff?: boolean
    // For text that is nowhere else, because a finger cannot hover.
    opensOnTap?: boolean
    // The control. It has the text as its name or description itself, so that it can be read at any time.
    control: Snippet<[Record<string, unknown>]>
  }
  let { text, isOff, opensOnTap, control }: Props = $props()

  let isOpen = $state(false)

  function open() {
    if (opensOnTap) isOpen = true
  }
</script>

<Tooltip.Root bind:open={isOpen} disabled={isOff} disableCloseOnTriggerClick={opensOnTap}>
  <Tooltip.Trigger onclick={open}>
    <!-- A link has no type, and the text would be read twice. -->
    {#snippet child({ props: { type, 'aria-describedby': description, ...props } })}{@render control(props)}{/snippet}
  </Tooltip.Trigger>
  <Tooltip.Portal>
    <!-- It starts past the edge of the sidebar. -->
    <Tooltip.Content strategy="fixed" side="right" sideOffset={16} collisionPadding={8}>
      {#snippet child({ props, wrapperProps, open })}
        {#if open}
          <div {...wrapperProps}><div {...props} role="tooltip" class="tooltip small">{text}</div></div>
        {/if}
      {/snippet}
    </Tooltip.Content>
  </Tooltip.Portal>
</Tooltip.Root>

<style>
  .tooltip {
    /* Bits UI copies it to the element that it places. */
    z-index: var(--layer-list);
    padding: 5px 10px;
    border: 1px solid var(--line-strong);
    border-radius: var(--radius-control);
    background: var(--overlay);
    white-space: pre-line;
  }
</style>
