<!-- The values of the charts as text. -->
<script lang="ts" module>
  export interface ValueColumn {
    title: string
    // One text for each step.
    texts: string[]
  }
</script>

<script lang="ts">
  import type { Measurements } from '../../../api/measurements'
  import { formatMoment } from './times'

  interface Props {
    label: string
    columns: ValueColumn[]
    measurements: Measurements
  }
  let { label, columns, measurements }: Props = $props()

  const newestFirst = $derived(measurements.times.map((time, index) => ({ time, index })).toReversed())
</script>

<!-- It scrolls inside its frame, so the keyboard has to reach it. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div role="region" aria-label={label} tabindex="0">
  <table aria-label={label}>
    <thead>
      <tr>
        <th scope="col">Time</th>
        {#each columns as { title } (title)}<th scope="col">{title}</th>{/each}
      </tr>
    </thead>
    <tbody>
      {#each newestFirst as { time, index } (time)}
        <tr>
          <th scope="row">{formatMoment(time, measurements.period)}</th>
          {#each columns as { title, texts } (title)}<td>{texts[index]}</td>{/each}
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  div {
    max-height: 480px;
    overflow: auto;
    border: 1px solid var(--line-strong);
    border-radius: var(--radius-surface);
  }

  table {
    width: 100%;
    border-spacing: 0;
    font-variant-numeric: tabular-nums;
  }

  th,
  td {
    height: 36px;
    padding: 0 12px;
    border-bottom: 1px solid var(--line);
    font-weight: 400;
    text-align: left;
    white-space: nowrap;
  }

  thead th {
    position: sticky;
    top: 0;
    border-color: var(--line-strong);
    background: var(--panel);
    color: var(--text-caption);
    font: 600 var(--type-caption) var(--font-text);
  }

  tbody tr:last-child > * {
    border-bottom: 0;
  }
</style>
