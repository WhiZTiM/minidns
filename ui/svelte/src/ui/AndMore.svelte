<!-- The first of several values, and how many follow: "192.0.2.70 +1 more". The rest is in the opened row. -->
<script lang="ts">
  import type { Snippet } from 'svelte'

  let { count, children }: { count: number; children: Snippet } = $props()
</script>

<span class="values">
  <span class="first">{@render children()}</span>
  {#if count > 0}<span class="count secondary">+{count} more</span>{/if}
</span>

<style>
  .values {
    display: flex;
    gap: 8px;
  }

  .first {
    overflow: hidden;
    min-width: 0;
    text-overflow: ellipsis;
  }

  .count {
    flex: none;
  }
</style>
