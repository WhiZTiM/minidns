<script lang="ts">
  import type { Snippet } from 'svelte'
  import { isInModal } from './modalContext'

  interface Props {
    title: string
    // A small grey heading.
    isQuiet?: boolean
    // At the end of the line: a link.
    aside?: Snippet
    children: Snippet
  }
  let { title, isQuiet, aside, children }: Props = $props()
</script>

<section>
  <header class={{ quiet: isQuiet }}>
    <svelte:element this={isInModal() ? 'h3' : 'h2'} class="heading">{title}</svelte:element>
    {#if aside}<div class="small">{@render aside()}</div>{/if}
  </header>
  {@render children()}
</section>

<style>
  section {
    min-width: 0;
  }

  header {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 12px;
  }

  .heading {
    font: 600 var(--type-section-title) var(--font-text);
  }

  .quiet {
    margin-bottom: 4px;
  }

  .quiet .heading {
    color: var(--text-caption);
    font: 600 var(--type-small) var(--font-text);
  }
</style>
