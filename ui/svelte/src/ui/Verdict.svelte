<script lang="ts">
  import type { Snippet } from 'svelte'
  import { isPhone } from './isPhone'
  import Mark, { type MarkKind } from './Mark.svelte'
  import { isInModal } from './modalContext'
  import Text from './Text.svelte'
  import type { Content } from './types'

  interface Props {
    kind?: MarkKind
    title: Content
    // Larger, and the h1 of the page.
    isPageTitle?: boolean
    // The sentence under the title.
    children?: Snippet
    actions?: Snippet
  }
  let { kind, title, isPageTitle, children, actions }: Props = $props()

  const headingLevel = $derived(isInModal() ? 'h3' : 'h2')
  const pageMarkSize = $derived(isPhone.current ? 16 : 18)
</script>

<div class={['verdict', { page: isPageTitle }]}>
  {#if kind}<span class="mark"><Mark {kind} size={isPageTitle ? pageMarkSize : 14} /></span>{/if}
  <div class="words">
    <svelte:element
      this={isPageTitle ? 'h1' : headingLevel}
      tabindex={isPageTitle ? -1 : undefined}
      class="title"
    >
      <Text content={title} />
    </svelte:element>
    {#if children}<div class="sentence">{@render children()}</div>{/if}
    {#if actions}<div class="actions">{@render actions()}</div>{/if}
  </div>
</div>

<style>
  .verdict {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    font: 600 var(--type-verdict) var(--font-text);
  }

  .page {
    gap: 12px;
    font: 600 var(--type-page-verdict) var(--font-text);
  }

  /* As high as a line of the title, so that the mark stands in its middle. */
  .mark {
    display: flex;
    align-items: center;
    height: 1lh;
  }

  .words {
    min-width: 0;
  }

  .title {
    font: inherit;
    letter-spacing: -0.01em;
    text-wrap: balance;
  }

  .sentence {
    max-width: 640px;
    margin-top: 4px;
    color: var(--text-secondary);
    font: 400 var(--type-sentence) var(--font-text);
    text-wrap: pretty;
  }

  .actions {
    margin-top: 16px;
    font: 400 var(--type-body) var(--font-text);
  }

  @media (width < 768px) {
    .page {
      gap: 10px;
    }
  }
</style>
