<script lang="ts">
  import { DropdownMenu } from 'bits-ui'
  import type { Snippet } from 'svelte'
  import Button from './Button.svelte'
  import Icon, { type IconName } from './Icon.svelte'
  import './list.css'
  import type { Action } from './types'

  type Props = {
    // A detail says what the action costs, such as "for 10 minutes".
    items: (Action & { icon?: IconName; detail?: string })[]
    look?: 'plain' | 'borderless' | 'link'
  } & (
    | { children: Snippet; icon?: IconName; 'aria-label'?: undefined }
    | { children?: undefined; icon: IconName; 'aria-label': string }
  )
  let { items, look = 'plain', icon, children, 'aria-label': label }: Props = $props()

  // Only after the menu has given the focus back, so that a dialog knows the button that it returns to. Bits UI has
  // a callback for "closed", but never calls it for a list without a closing animation.
  function choose(item: Action) {
    if (!item.disabled) setTimeout(() => item.onChoose?.())
  }
</script>

<DropdownMenu.Root>
  <DropdownMenu.Trigger>
    {#snippet child({ props })}
      {#if children}
        <Button {...props} {look} {icon}>{@render children()}<Icon name="chevron" size={14} /></Button>
      {:else}
        <Button {...props} {look} icon={icon!} aria-label={label!} />
      {/if}
    {/snippet}
  </DropdownMenu.Trigger>
  <!-- The lock that Bits UI puts on the page would stay after the menu is closed. -->
  <DropdownMenu.Content
    strategy="fixed"
    sideOffset={6}
    collisionPadding={8}
    align={children ? 'start' : 'end'}
    preventScroll={false}
  >
    {#snippet child({ props, wrapperProps, open })}
      {#if open}
        <div {...wrapperProps}>
          <div {...props} class="list items">
            {#each items as item (item.text)}
              <!-- The arrow keys reach a disabled item too, so that its reason can be read. -->
              <DropdownMenu.Item closeOnSelect={!item.disabled} onSelect={() => choose(item)}>
                {#snippet child({ props })}
                  <svelte:element
                    this={item.href && !item.disabled ? 'a' : 'div'}
                    href={item.disabled ? undefined : item.href}
                    {...props}
                    aria-disabled={item.disabled ? 'true' : undefined}
                    class="list-item"
                  >
                    {#if item.icon}<Icon name={item.icon} />{/if}
                    <span>{item.text}</span>
                    {#if typeof item.disabled === 'string' || item.detail}
                      <span class="list-detail">{typeof item.disabled === 'string' ? item.disabled : item.detail}</span>
                    {/if}
                  </svelte:element>
                {/snippet}
              </DropdownMenu.Item>
            {/each}
          </div>
        </div>
      {/if}
    {/snippet}
  </DropdownMenu.Content>
</DropdownMenu.Root>

<style>
  .items {
    min-width: 200px;
  }

  /* As near to the text as in the navigation. */
  .items :global(svg) {
    margin-right: -4px;
    color: var(--text-secondary);
  }
</style>
