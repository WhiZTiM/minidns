<!-- A few small charts below each other, each in a row with its name and its value, as in a table. -->
<script lang="ts" module>
  import type { NodeState, Values } from '../../../api/measurements'

  export type ChartRow = { title: string; names: string[] } & (
    | { kind: 'line' | 'bars'; values: Values; format: (value: number | null) => string }
    | { kind: 'states'; values: NodeState[] }
  )
</script>

<script lang="ts">
  import type { Measurements } from '../../../api/measurements'
  import ChartFrame from '../../../ui/ChartFrame.svelte'
  import { drawLine, getScaleEnd } from './draw'
  import { readSteps, type Reading } from './reading.svelte'
  import { findStep, formatMoment, getTicks } from './times'

  interface Props {
    title: string
    // Each has a title such as "Missing on pi-2", and the names of nodes in it.
    rows: ChartRow[]
    // The least that the scale of the bars covers, so that a single change does not fill its row.
    least?: number
    measurements: Measurements
    reading: Reading
  }
  let { title, rows, least = 0, measurements, reading }: Props = $props()

  const height = 28
  const bottom = 25

  let width = $state(0)

  const count = $derived(measurements.times.length)
  const slot = $derived(width / count)
  const ticks = $derived(getTicks(measurements).filter(({ index }) => index * slot < width - 32))
  const index = $derived(reading.index)
  const moment = $derived(index === null ? 'Now' : formatMoment(measurements.times[index], measurements.period))
  // Lines are compared with each other. Bars of changes made and of changes missing are not.
  const lineEnd = $derived(getScaleEnd(Math.max(...rows.filter(({ kind }) => kind === 'line').flatMap(getNumbers))))

  function getNumbers(row: ChartRow) {
    return row.kind === 'states' ? [] : row.values.map((value) => value ?? 0)
  }

  function getX(step: number) {
    return (step + 0.5) * slot
  }

  function getY(value: number, end: number) {
    return bottom - (value / end) * 21
  }

  function describe(row: ChartRow) {
    const step = index ?? count - 1
    return row.kind === 'states' ? row.values[step] : row.format(row.values[step])
  }

  // Steps with the same state become one piece.
  function getPieces(states: NodeState[]) {
    const starts = states.flatMap((state, step) => (state === states[step - 1] ? [] : [step]))
    return starts.map((start, place) => ({ start, end: starts[place + 1] ?? states.length, state: states[start] }))
  }

  // The names in a title are written as names.
  function splitTitle({ title, names }: ChartRow) {
    return title.split(' ').map((word) => ({ word, isName: names.includes(word) }))
  }
</script>

<ChartFrame isFlush>
  {#snippet head()}
    <h3 class="caption">{title}</h3>
    <span class="moment caption">{moment}</span>
  {/snippet}
  {#each rows as row (row.title)}
    {const end = $derived(row.kind === 'line' ? lineEnd : Math.max(least, ...getNumbers(row)))}
    <div class="row-chart small">
      <span class="title">
        {#each splitTitle(row) as { word, isName }, place (place)}
          {#if isName}<code>{word}</code>{:else}{word}{/if}{' '}
        {/each}
      </span>
      <span class="value">{describe(row)}</span>
      <div class="plot" bind:clientWidth={width}>
        <svg
          role="slider"
          aria-label={row.title}
          aria-valuemin={0}
          aria-valuemax={count - 1}
          aria-valuenow={index ?? count - 1}
          aria-valuetext="{describe(row)}, {moment}"
          tabindex="0"
          {width}
          {height}
          {@attach readSteps(reading, count, () => width)}
        >
          {#each measurements.events as event (event.at)}
            <path class="event" d="M{Math.round(getX(findStep(measurements, event.at))) + 0.5} 0V{height}" />
          {/each}
          {#if row.kind === 'states'}
            {#each getPieces(row.values) as piece (piece.start)}
              <rect
                class={{ primary: piece.state === 'Primary', silent: piece.state === 'No answer' }}
                x={piece.start * slot + 0.5}
                y="8"
                width={Math.max(3, (piece.end - piece.start) * slot - 1)}
                height="12"
                rx="2"
              />
            {/each}
          {:else if row.kind === 'line'}
            <path class="line" d={drawLine(row.values, getX, (value) => getY(value, end))} />
          {:else}
            <path class="grid" d="M0 {bottom + 0.5}H{width}" />
            {#each row.values as value, step (step)}
              {#if value}
                <rect
                  class="bar"
                  x={step * slot + 0.5}
                  y={getY(value, end)}
                  width={Math.max(2, slot - 1.5)}
                  height={bottom - getY(value, end)}
                  rx="1"
                />
              {/if}
            {/each}
          {/if}
          {#if index !== null}<path class="read" d="M{Math.round(getX(index)) + 0.5} 0V{height}" />{/if}
        </svg>
      </div>
    </div>
  {/each}
  <div class="row-chart axis" aria-hidden="true">
    <div class="plot">
      <svg {width} height="18">
        {#each ticks as tick (tick.index)}
          <path class="event" d="M{tick.index * slot} 0v5" />
          <text x={tick.index * slot + 4} y="13">{tick.text}</text>
        {/each}
      </svg>
    </div>
  </div>
</ChartFrame>

<style>
  .moment {
    margin-left: auto;
    font-weight: 600;
  }

  .row-chart {
    display: grid;
    grid-template: 'title value' auto 'plot plot' auto / 1fr auto;
    padding: 6px 0;
    border-bottom: 1px solid var(--line);
  }

  .title {
    grid-area: title;
  }

  .value {
    grid-area: value;
    font-variant-numeric: tabular-nums;
    text-align: right;
  }

  .plot {
    position: relative;
    grid-area: plot;
    min-width: 0;
    height: 28px;
  }

  .axis {
    border-bottom: 0;
  }

  .axis .plot {
    height: 18px;
  }

  @media (width >= 1000px) {
    .row-chart {
      grid-template: 'title plot value' auto / 150px minmax(0, 1fr) 150px;
      align-items: center;
      height: 36px;
      padding: 0 12px;
    }

    .axis {
      height: 26px;
    }
  }

  svg {
    position: absolute;
    display: block;
    touch-action: pan-y;
  }

  svg:focus:not(:focus-visible) {
    outline: none;
  }

  path {
    fill: none;
  }

  .event {
    stroke: var(--line-strong);
  }

  .grid {
    stroke: var(--line);
  }

  .line {
    stroke: var(--bar-answered);
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .read {
    stroke: var(--text);
  }

  rect {
    fill: var(--line);
  }

  .bar {
    fill: var(--bar-answered);
  }

  .primary {
    fill: var(--bar-cache);
  }

  .silent {
    fill: var(--danger-tint);
    stroke: var(--danger-line);
  }

  text {
    fill: var(--text-caption);
    font-size: 11px;
  }
</style>
