<script lang="ts">
  import type { Snippet } from 'svelte'

  let { title, children }: { title: string; children: Snippet } = $props()
</script>

<section aria-label={title}>
  <h2>{title}</h2>
  <div class="stack">{@render children()}</div>
</section>

<style>
  section {
    padding-bottom: 8px;
  }

  h2 {
    margin-bottom: 16px;
    padding-bottom: 8px;
    border-bottom: 1px solid var(--line-strong);
    font: 600 0.9375rem / 1.25rem var(--font-text);
  }
</style>
