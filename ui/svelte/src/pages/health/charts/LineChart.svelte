<!-- One measurement over time, with a line for each node. The legend says which colour is which, and its value. -->
<script lang="ts" module>
  import type { Values } from '../../../api/measurements'

  export interface Series {
    name: string
    color: string
    values: Values
    // In place of a value: "No answer".
    missing?: string
  }
</script>

<script lang="ts">
  import type { Measurements } from '../../../api/measurements'
  import ChartFrame from '../../../ui/ChartFrame.svelte'
  import Swatch from '../../../ui/Swatch.svelte'
  import { drawLine, getScaleEnd } from './draw'
  import { readSteps, type Reading } from './reading.svelte'
  import { formatMoment, getTicks } from './times'

  interface Props {
    title: string
    note?: string
    series: Series[]
    limit?: number
    // The start of the scale, and the least that it covers, so that a small change does not fill the chart.
    from?: number
    least?: number
    format: (value: number) => string
    measurements: Measurements
    reading: Reading
  }
  let { title, note, series, limit, from = 0, least = 0, format, measurements, reading }: Props = $props()

  const height = 236
  const top = 8
  const bottom = 210
  const scaleWidth = 52

  let width = $state(0)

  const count = $derived(measurements.times.length)
  const plotWidth = $derived(Math.max(0, width - scaleWidth))
  const slot = $derived(plotWidth / count)
  const ticks = $derived(getTicks(measurements))
  const end = $derived(
    getScaleEnd(Math.max(least, limit ?? 0, ...series.flatMap(({ values }) => values.map((value) => value ?? 0)))),
  )
  const step = $derived(reading.index ?? count - 1)
  const moment = $derived(reading.index === null ? 'Now' : formatMoment(measurements.times[step], measurements.period))

  function describe({ values, missing }: Series) {
    const value = values[step]
    return value === null ? (missing ?? 'No data') : format(value)
  }

  // The scale has whole numbers mostly, so it does without their ".0".
  function formatScale(value: number) {
    return format(value).replace('.0', '')
  }

  function getX(index: number) {
    return (index + 0.5) * slot
  }

  function getY(value: number) {
    return bottom - ((Math.max(value, from) - from) / (end - from)) * (bottom - top)
  }

  function isFaded(name: string) {
    const { clearSeries } = reading
    return clearSeries !== name && series.some((one) => one.name === clearSeries)
  }
</script>

<ChartFrame>
  {#snippet head()}
    <h3 class="caption">{title}</h3>
    {#if note}<span class="secondary">{note}</span>{/if}
    <span class="moment caption">{moment}</span>
  {/snippet}
  <div class="plot" style:height="{height}px" bind:clientWidth={width}>
    <!-- A slider, so that a screen reader says what the arrow keys read. -->
    <svg
      role="slider"
      aria-label={title}
      aria-valuemin={0}
      aria-valuemax={count - 1}
      aria-valuenow={step}
      aria-valuetext="{series.map((one) => `${one.name} ${describe(one)}`).join(', ')}, {moment}"
      tabindex="0"
      {width}
      {height}
      {@attach readSteps(reading, count, () => plotWidth)}
    >
      <path class="grid" d="M0 {top + 0.5}H{plotWidth}M0 {(top + bottom) / 2 + 0.5}H{plotWidth}" />
      <text class="scale" x={width} y={top + 4}>{formatScale(end)}</text>
      <text class="scale" x={width} y={(top + bottom) / 2 + 4}>{formatScale((end + from) / 2)}</text>
      <text class="scale" x={width} y={bottom + 4}>{formatScale(from)}</text>
      <path class="baseline" d="M0 {bottom + 0.5}H{plotWidth}" />
      {#each ticks as tick (tick.index)}
        <path class="tick" d="M{tick.index * slot} {bottom}v5" />
        {#if tick.index * slot < plotWidth - 32}<text x={tick.index * slot + 4} y={bottom + 17}>{tick.text}</text>{/if}
      {/each}
      {#if limit !== undefined}
        <path class="limit" d="M0 {getY(limit)}H{plotWidth}" />
        <text x="2" y={getY(limit) - 5}>Limit {formatScale(limit)}</text>
      {/if}
      {#if reading.index !== null}<path class="read" d="M{Math.round(getX(step)) + 0.5} {top}V{bottom}" />{/if}
      {#each series as { name, color, values } (name)}
        {const value = $derived(values[step])}
        <g class={{ faded: isFaded(name) }} style:--color={color}>
          <path class="line" d={drawLine(values, getX, getY)} />
          {#if reading.index !== null && value !== null}<circle cx={getX(step)} cy={getY(value)} r="4.5" />{/if}
        </g>
      {/each}
    </svg>
  </div>
  <ul class="legend small">
    {#each series as one (one.name)}
      <li>
        <button
          class={{ faded: isFaded(one.name) }}
          type="button"
          aria-pressed={reading.keptSeries === one.name}
          onclick={() => reading.toggleSeries(one.name)}
          onpointerenter={() => (reading.pointedSeries = one.name)}
          onpointerleave={() => (reading.pointedSeries = null)}
        >
          <Swatch color={one.color} isLine />
          <span class="secondary">{one.name}</span>
          <strong>{describe(one)}</strong>
        </button>
      </li>
    {/each}
  </ul>
</ChartFrame>

<style>
  .moment {
    margin-left: auto;
    font-weight: 600;
  }

  .plot {
    position: relative;
  }

  svg {
    /* Out of the flow, so that the chart never holds its container wide. */
    position: absolute;
    display: block;
    touch-action: pan-y;
  }

  /* Browsers also draw a ring of their own on an SVG that was tapped or clicked. */
  svg:focus:not(:focus-visible) {
    outline: none;
  }

  path {
    fill: none;
  }

  .grid {
    stroke: var(--line);
  }

  .tick {
    stroke: var(--line-strong);
  }

  .baseline {
    stroke: var(--text-caption);
  }

  .limit {
    stroke: var(--mark-warn);
    stroke-dasharray: 4 4;
  }

  .read {
    stroke: var(--text-caption);
  }

  .line {
    stroke: var(--color);
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  circle {
    fill: var(--color);
    stroke: var(--page);
    stroke-width: 2;
  }

  .faded {
    opacity: 0.2;
  }

  text {
    fill: var(--text-caption);
    font-size: 11px;
  }

  .scale {
    text-anchor: end;
  }

  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 8px;
    padding-bottom: 8px;
  }

  button {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 1.75rem;
    padding: 0 8px;
    border: 1px solid transparent;
    border-radius: var(--radius-small);
    background: none;
    color: inherit;
    font: inherit;
    font-variant-numeric: tabular-nums;
    cursor: pointer;
  }

  button:hover {
    background: var(--hover);
  }

  button[aria-pressed='true'] {
    border-color: var(--line-control);
    background: var(--hover);
  }

  button.faded {
    opacity: 0.5;
  }

  @media (width < 768px) {
    .legend {
      gap: 0;
    }

    button {
      min-height: 2.75rem;
      padding: 0 4px;
    }
  }

  @media (forced-colors: active) {
    button[aria-pressed='false'] {
      border-color: Canvas;
    }
  }
</style>
