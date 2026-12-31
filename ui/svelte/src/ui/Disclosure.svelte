<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'

  interface Props {
    title: string
    // What is set inside: "Remembered for 5 minutes".
    summary: string
    isOpen?: boolean
    children: Snippet
  }
  let { title, summary, isOpen = $bindable(), children }: Props = $props()
</script>

<details bind:open={isOpen}>
  <summary>
    <span class="chevron"><Icon name="right" size={14} /></span>
    <strong>{title}</strong>
    <span class="small secondary">{summary}</span>
  </summary>
  <div class="content">{@render children()}</div>
</details>

<style>
  details {
    border: 1px solid var(--line);
    border-width: 1px 0;
  }

  /* Two in a row share a line. */
  details + :global(details) {
    border-top: 0;
  }

  summary {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: var(--control-height);
    padding: 4px 0;
    list-style: none;
    cursor: pointer;
  }

  summary::-webkit-details-marker {
    display: none;
  }

  /* The title wraps only when the words after it have given up their room. */
  .secondary {
    flex-shrink: 99;
  }

  .chevron {
    flex: none;
    display: flex;
  }

  details[open] .chevron {
    transform: rotate(90deg);
  }

  .content {
    padding: 4px 0 16px 22px;
  }
</style>
