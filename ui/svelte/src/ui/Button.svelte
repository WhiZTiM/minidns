<script lang="ts" module>
  import type { Snippet } from 'svelte'
  import type { HTMLButtonAttributes } from 'svelte/elements'
  import type { IconName } from './Icon.svelte'

  type ButtonProps = {
    // A string is the reason, shown beside the button.
    disabled?: boolean | string
    // "link" is for an action. What leads to another page and looks like a link is an <a>.
    look?: 'plain' | 'primary' | 'borderless' | 'link'
    // For plain and primary. "danger" deletes something or takes it away from someone, without an Undo. "accent" is
    // for a special action, at most once on a page.
    kind?: 'danger' | 'accent'
    href?: string
  } & ({ children: Snippet; icon?: IconName } | { children?: undefined; icon: IconName; 'aria-label': string }) &
    Omit<HTMLButtonAttributes, 'disabled' | 'class' | 'style' | 'children'>
</script>

<script lang="ts">
  import Icon from './Icon.svelte'

  let { look = 'plain', kind, icon, href, disabled, onclick, children, ...attributes }: ButtonProps = $props()

  const id = $props.id()
  const isLink = $derived(href !== undefined)
  const reason = $derived(typeof disabled === 'string' ? disabled : undefined)

  // A disabled button keeps the focus and can be read, so it is not disabled for the browser.
  function click(event: MouseEvent & { currentTarget: HTMLButtonElement }) {
    if (disabled) event.preventDefault()
    else onclick?.(event)
  }
</script>

<!-- One element in every state, or it would lose the focus when the state changes. -->
<svelte:element
  this={isLink ? 'a' : 'button'}
  type={isLink ? undefined : 'button'}
  aria-describedby={reason && id}
  {...attributes}
  href={disabled ? undefined : href}
  role={isLink && disabled ? 'link' : attributes.role}
  tabindex={isLink && disabled ? 0 : attributes.tabindex}
  aria-disabled={disabled ? 'true' : undefined}
  class={['button', look, kind, { square: !children }]}
  onclick={click}
>
  {#if icon}<Icon name={icon} />{/if}{@render children?.()}
</svelte:element>
{#if reason}<span {id} class="small secondary">{reason}</span>{/if}

<style>
  .button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    max-width: 100%;
    min-height: var(--control-height);
    /* Seen only when the words take more than one line. */
    padding: 6px 12px;
    border: 1px solid var(--edge, var(--line-control));
    border-radius: var(--radius-control);
    background: var(--tint, transparent);
    color: var(--ink, var(--text));
    font: 500 var(--type-control) var(--font-text);
    text-align: center;
    text-decoration: none;
    cursor: pointer;
  }

  .danger {
    --ink: var(--danger-text);
    --tint: var(--danger-tint);
    --tint-hover: var(--danger-hover);
    --edge: var(--danger-line);
    --solid: var(--mark-bad);
  }

  .accent {
    --ink: var(--accent-text);
    --tint: var(--accent-tint);
    --tint-hover: var(--accent-hover);
    --edge: var(--accent-line);
    --solid: var(--mark-blocked);
  }

  .primary {
    border-color: var(--solid, var(--text));
    background: var(--solid, var(--text));
    color: var(--page);
    font-weight: 600;
  }

  .borderless {
    gap: 8px;
    padding: 6px 10px;
    border: 0;
    font-weight: 400;
  }

  .square {
    flex: none;
    width: var(--control-height);
    height: var(--control-height);
    padding: 0;
  }

  .link {
    position: relative;
    min-height: 0;
    padding: 0;
    border: 0;
    border-radius: var(--radius-small);
    font: inherit;
    text-align: inherit;
    text-decoration: underline 1px var(--line-control);
    text-underline-offset: 3px;
  }

  /* A phone keeps the hover after a tap, so only a pointer that can hover gets it. */
  @media (hover: hover) {
    .plain:hover,
    .borderless:hover {
      background: var(--tint-hover, var(--hover));
    }

    .primary:hover {
      opacity: 0.86;
    }

    .link:hover {
      text-decoration: underline 2px var(--text);
    }
  }

  .plain:active,
  .borderless:active {
    background: var(--edge, var(--line-strong));
  }

  .primary:active {
    opacity: 0.72;
  }

  .button[aria-disabled] {
    border-color: var(--line-strong);
    background: transparent;
    color: var(--text-caption);
    opacity: 1;
    text-decoration: none;
    cursor: not-allowed;
  }

  /* On a phone a link keeps its size and takes taps on a height of 44 px. */
  @media (width < 768px) {
    .link::after {
      content: '';
      position: absolute;
      inset: calc(50% - 22px) 0;
    }
  }
</style>
