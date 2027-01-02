<!-- The role that each node had over time, in rows below each other, as in a table. -->
<script lang="ts">
  import type { Measurements, NodeState } from '../../../api/measurements'
  import ChartFrame from '../../../ui/ChartFrame.svelte'
  import { readSteps, type Reading } from './reading.svelte'
  import { formatMoment, getTicks } from './times'

  interface Props {
    title: string
    // By the name of the node.
    states: Record<string, NodeState[]>
    measurements: Measurements
    reading: Reading
  }
  let { title, states, measurements, reading }: Props = $props()

  const height = 28

  let width = $state(0)

  const count = $derived(measurements.times.length)
  const slot = $derived(width / count)
  const ticks = $derived(getTicks(measurements).filter(({ index }) => index * slot < width - 32))
  const index = $derived(reading.index)
  const moment = $derived(index === null ? 'Now' : formatMoment(measurements.times[index], measurements.period))

  function getX(step: number) {
    return (step + 0.5) * slot
  }

  // Steps with the same state become one piece.
  function getPieces(states: NodeState[]) {
    const starts = states.flatMap((state, step) => (state === states[step - 1] ? [] : [step]))
    return starts.map((start, place) => ({ start, end: starts[place + 1] ?? states.length, state: states[start] }))
  }
</script>

<ChartFrame isFlush>
  {#snippet head()}
    <h3 class="caption">{title}</h3>
    <span class="moment caption">{moment}</span>
  {/snippet}
  {#each Object.entries(states) as [name, values] (name)}
    <div class="row-chart small">
      <code class="title">{name}</code>
      <span class="value">{values[index ?? count - 1]}</span>
      <div class="plot" style:height="{height}px" bind:clientWidth={width}>
        <svg
          role="slider"
          aria-label="{title}, {name}"
          aria-valuemin={0}
          aria-valuemax={count - 1}
          aria-valuenow={index ?? count - 1}
          aria-valuetext="{values[index ?? count - 1]}, {moment}"
          tabindex="0"
          {width}
          {height}
          {@attach readSteps(reading, count, () => width)}
        >
          {#each getPieces(values) as piece (piece.start)}
            <rect
              class={{ primary: piece.state === 'Primary', silent: piece.state === 'No answer' }}
              x={piece.start * slot + 0.5}
              y="8"
              width={Math.max(3, (piece.end - piece.start) * slot - 1)}
              height="12"
              rx="2"
            />
          {/each}
          {#if index !== null}<path class="read" d="M{Math.round(getX(index)) + 0.5} 0V{height}" />{/if}
        </svg>
      </div>
    </div>
  {/each}
  <div class="row-chart axis" aria-hidden="true">
    <div class="plot">
      <svg {width} height="18">
        {#each ticks as tick (tick.index)}
          <path class="tick" d="M{tick.index * slot} 0v5" />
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
      padding: 4px 12px 3px;
    }

    .axis {
      padding: 4px 12px;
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

  .tick {
    stroke: var(--line-strong);
  }

  .read {
    stroke: var(--text);
  }

  rect {
    fill: var(--line);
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
