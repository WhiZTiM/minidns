<!-- The frame of Table around a chart. Like there, a narrow screen has no room for it and keeps the line. -->
<script lang="ts">
  import type { Snippet } from 'svelte'

  interface Props {
    // The name of the chart, and what it says.
    head: Snippet
    // For a table in place of the chart, which has spaces of its own.
    isFlush?: boolean
    children: Snippet
  }
  let { head, isFlush, children }: Props = $props()
</script>

<div class="chart">
  <div class="head small">{@render head()}</div>
  <div class={{ body: !isFlush }}>{@render children()}</div>
</div>

<style>
  .chart {
    min-width: 0;
  }

  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 20px;
    padding-bottom: 8px;
    border-bottom: 1px solid var(--line-strong);
  }

  .body {
    padding-top: 12px;
  }

  @media (width >= 1000px) {
    .chart {
      overflow: clip;
      border: 1px solid var(--line-strong);
      border-radius: var(--radius-surface);
    }

    .head {
      padding: 8px 12px;
      background: var(--panel);
    }

    .body {
      padding: 12px 12px 4px;
    }
  }
</style>
