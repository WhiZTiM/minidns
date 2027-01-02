<!-- One measurement over time, as a line or as bars. -->
<script lang="ts">
  import type { Measurements, Values } from '../../../api/measurements'
  import ChartFrame from '../../../ui/ChartFrame.svelte'
  import { drawBand, drawLine, getScaleEnd } from './draw'
  import { readSteps, type Reading } from './reading.svelte'
  import { findStep, formatMoment, getTicks } from './times'

  interface Props {
    title: string
    note?: string
    values: Values
    // Drawn as an area above the line.
    highest?: Values
    hasBars?: boolean
    // The newest measurement. Left out if the newest step says more.
    now?: number
    limit?: number
    // The ends of the scale. Without them it starts at 0 and ends above the highest value.
    from?: number
    to?: number
    format: (value: number) => string
    measurements: Measurements
    // The moments with a line.
    events: number[]
    reading: Reading
  }
  let props: Props = $props()
  const { title, note, values, highest, hasBars, now, limit, from = 0, to, format } = $derived(props)
  const { measurements, events, reading } = $derived(props)

  const height = 148
  const top = 8
  const bottom = 122
  const scaleWidth = 52

  let width = $state(0)

  const plotWidth = $derived(Math.max(0, width - scaleWidth))
  const slot = $derived(plotWidth / values.length)
  const end = $derived(to ?? getScaleEnd(Math.max(limit ?? 0, ...(highest ?? values).map((value) => value ?? 0))))
  const ticks = $derived(getTicks(measurements))

  const index = $derived(reading.index)
  const value = $derived(index === null ? (now ?? values.at(-1)!) : values[index])
  const high = $derived(index === null ? undefined : highest?.[index])
  const moment = $derived.by(() => {
    if (index === null) return now === undefined ? 'newest' : 'now'
    return formatMoment(measurements.times[index], measurements.period)
  })
  const words = $derived.by(() => {
    if (value === null) return 'No data'
    return high === undefined || high === null ? format(value) : `${format(value)}, at most ${format(high)}`
  })

  // The scale has whole numbers mostly, so it does without their ".0".
  function formatScale(measured: number) {
    return format(measured).replace('.0', '')
  }

  function getX(step: number) {
    return (step + 0.5) * slot
  }

  function getY(measured: number) {
    return bottom - ((Math.min(measured, end) - from) / (end - from)) * (bottom - top)
  }
</script>

<ChartFrame>
  {#snippet head()}
    <h3 class="caption">{title}</h3>
    {#if note && index === null}<span class="secondary">{note}</span>{/if}
    <span class="reading"><strong>{words}</strong> <span class="caption">{moment}</span></span>
  {/snippet}
  <div class="plot" bind:clientWidth={width}>
    <!-- A slider, so that a screen reader says what the arrow keys read. -->
    <svg
      role="slider"
      aria-label={title}
      aria-valuemin={0}
      aria-valuemax={values.length - 1}
      aria-valuenow={index ?? values.length - 1}
      aria-valuetext="{words}, {moment}"
      tabindex="0"
      {width}
      {height}
      {@attach readSteps(reading, values.length, () => plotWidth)}
    >
      <path class="grid" d="M0 {top + 0.5}H{plotWidth}M0 {(top + bottom) / 2 + 0.5}H{plotWidth}" />
      <text class="scale" x={width} y={top + 4}>{formatScale(end)}</text>
      <text class="scale" x={width} y={(top + bottom) / 2 + 4}>{formatScale((end + from) / 2)}</text>
      <text class="scale" x={width} y={bottom + 4}>{formatScale(from)}</text>
      {#each events as event (event)}
        <path class="event" d="M{Math.round(getX(findStep(measurements, event))) + 0.5} {top}V{bottom}" />
      {/each}
      {#if hasBars}
        {#each values as amount, step (step)}
          {#if amount}
            <rect
              class="bar"
              x={step * slot + 0.5}
              y={getY(amount)}
              width={Math.max(1.5, slot - 1.5)}
              height={bottom - getY(amount)}
              rx="1"
            />
          {/if}
        {/each}
      {:else}
        {#if highest}<path class="highest" d={drawBand(values, highest, getX, getY)} />{/if}
        <path class="line" d={drawLine(values, getX, getY)} />
      {/if}
      {#if limit !== undefined}
        <path class="limit" d="M0 {getY(limit)}H{plotWidth}" />
        <text x="2" y={getY(limit) - 5}>Limit {formatScale(limit)}</text>
      {/if}
      <path class="baseline" d="M0 {bottom + 0.5}H{plotWidth}" />
      {#each ticks as tick (tick.index)}
        <path class="event" d="M{tick.index * slot} {bottom}v5" />
        {#if tick.index * slot < plotWidth - 32}<text x={tick.index * slot + 4} y={bottom + 17}>{tick.text}</text>{/if}
      {/each}
      {#if index !== null}
        <path class="read" d="M{Math.round(getX(index)) + 0.5} {top}V{bottom}" />
        {#if !hasBars && value !== null}<circle cx={getX(index)} cy={getY(value)} r="4.5" />{/if}
      {/if}
    </svg>
  </div>
</ChartFrame>

<style>
  .reading {
    margin-left: auto;
    font-variant-numeric: tabular-nums;
  }

  .plot {
    position: relative;
    height: 148px;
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

  .event {
    stroke: var(--line-strong);
  }

  .baseline {
    stroke: var(--text-caption);
  }

  .line {
    stroke: var(--bar-answered);
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .highest {
    fill: var(--line-strong);
  }

  .bar {
    fill: var(--bar-answered);
  }

  .limit {
    stroke: var(--mark-warn);
  }

  .read {
    stroke: var(--text);
  }

  circle {
    fill: var(--text);
    stroke: var(--page);
    stroke-width: 2;
  }

  text {
    fill: var(--text-caption);
    font-size: 11px;
  }

  .scale {
    text-anchor: end;
  }
</style>
