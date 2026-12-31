<!-- A line with an arrow, and what opens under it. That is drawn only then, so a schema may have itself inside. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from '../../ui/Icon.svelte'

  // The label is for a screen reader, which reads the line without what stands around it.
  let { title, label, children }: { title: string; label: string; children: Snippet } = $props()

  let isOpen = $state(false)
</script>

<details bind:open={isOpen}>
  <summary aria-label={label}><span class="chevron"><Icon name="right" size={14} /></span>{title}</summary>
  {#if isOpen}{@render children()}{/if}
</details>

<style>
  summary {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 4px 0;
    list-style: none;
    font-size: 0.8125rem;
    cursor: pointer;
  }

  summary::-webkit-details-marker {
    display: none;
  }

  .chevron {
    display: flex;
  }

  details[open] > summary .chevron {
    transform: rotate(90deg);
  }
</style>
