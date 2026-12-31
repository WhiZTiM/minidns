<script lang="ts">
  import { formatCount } from '../../format'
  import type { Dashboard, Range } from '../../mockRedesign'
  import Button from '../../ui/Button.svelte'
  import { isPhone } from '../../ui/isPhone'
  import Swatch from './Swatch.svelte'

  interface Props {
    buckets: Dashboard['buckets']
    range: Range
    isEmpty: boolean
  }
  let { buckets, range, isEmpty }: Props = $props()

  // Vertical positions. Answered queries grow up from the baseline, blocked ones down.
  const top = 8
  const baseline = 168
  const bottom = 208
  const height = 252
  const answeredHeight = baseline - top
  const answeredColor = 'var(--bar-answered)'
  const blockedColor = 'var(--mark-blocked)'
  const limits = [2000, 5000, 10_000, 20_000, 50_000]

  let width = $state(0)
  let isTableShown = $state(false)
  let readIndex = $state<number | null>(null)
  let chart = $state<SVGSVGElement>()

  const plotWidth = $derived(Math.max(0, width - (isPhone.current ? 36 : 44)))
  const slot = $derived(plotWidth / buckets.length)
  const gap = $derived(isPhone.current ? 2 : 4)
  const barWidth = $derived(Math.max(0, slot - gap))

  // The space below the baseline is a quarter of the space above it, and so is its limit.
  const peak = $derived(isEmpty ? 0 : Math.max(...buckets.map((b) => Math.max(b.answered, b.blocked * 4))))
  const limit = $derived(limits.find((n) => n >= peak) ?? peak)
  const scale = $derived(answeredHeight / limit)
  const gridLines = $derived([
    { y: top, value: limit },
    { y: top + answeredHeight / 2, value: limit / 2 },
    { y: bottom, value: limit / 4 },
  ])

  const midnight = $derived(range === '24h' ? buckets.findIndex((b) => b.time === '00:00') : -1)
  const ticks = $derived(
    buckets.flatMap(({ time }, i) => {
      const isTick = range === '24h' ? /^(00|06|12|18):00$/.test(time) : time !== buckets[i - 1]?.time
      return isTick ? [{ i, time }] : []
    }),
  )

  const title = $derived(range === '24h' ? 'Queries per 30 minutes' : 'Queries per 3.5 hours')
  const chartName = $derived(
    `${title} over the last ${range === '24h' ? '24 hours' : '7 days'}. Answered above the line, blocked below.`,
  )

  const read = $derived(readIndex === null ? null : buckets[readIndex])
  const readTime = $derived.by(() => {
    if (readIndex === null) return ''
    const { time } = buckets[readIndex]
    // The buckets cover exactly a day, so the last one ends at the time at which the first one starts.
    return range === '24h' ? `${time} to ${buckets[(readIndex + 1) % buckets.length].time}` : time
  })

  function readAtPointer(event: PointerEvent) {
    if (isEmpty || !chart) return
    const box = chart.getBoundingClientRect()
    const x = event.clientX - box.left
    const y = event.clientY - box.top
    const isOverSlot = x >= 0 && x < plotWidth && y >= top && y <= bottom
    readIndex = isOverSlot ? Math.floor(x / slot) : null
  }

  function readWithKeys(event: KeyboardEvent) {
    const last = buckets.length - 1
    const targets: Record<string, number> = {
      ArrowLeft: readIndex === null ? last : Math.max(0, readIndex - 1),
      ArrowRight: readIndex === null ? 0 : Math.min(last, readIndex + 1),
      Home: 0,
      End: last,
    }
    const target = targets[event.key]
    if (target === undefined) return
    event.preventDefault()
    readIndex = target
  }

  function switchView() {
    isTableShown = !isTableShown
    stopReading()
  }

  function stopReading() {
    readIndex = null
  }
</script>

<svelte:window
  onpointerdown={(event) => {
    if (!chart?.contains(event.target as Node)) stopReading()
  }}
/>

<div class="block">
  <div class="head small">
    <h3 class="caption">{title}</h3>
    {#if !isTableShown}
      <!-- Always present, so that a screen reader announces what is put into it. -->
      <span class="reading" role="status"
        >{#if read}
          <strong>{readTime}</strong>
          <span class="item"><Swatch color={answeredColor} />{formatCount(read.answered)} answered</span>
          <span class="item"><Swatch color={blockedColor} />{formatCount(read.blocked)} blocked</span>
        {/if}</span
      >
      {#if !read}
        <span class="item secondary"><Swatch color={answeredColor} />Answered, above the line</span>
        <span class="item secondary"><Swatch color={blockedColor} />Blocked, below</span>
      {/if}
    {/if}
    {#if !isEmpty}
      <span class="switch">
        <Button look="link" onclick={switchView}>{isTableShown ? 'Show as chart' : 'Show as table'}</Button>
      </span>
    {/if}
  </div>

  {#if isTableShown}
    <table aria-label={title}>
      <thead>
        <tr>
          <th scope="col">Time</th>
          <th scope="col" class="number">Answered</th>
          <th scope="col" class="number">Blocked</th>
        </tr>
      </thead>
      <tbody>
        {#each buckets as bucket, i (i)}
          <tr>
            <th scope="row">{bucket.time}</th>
            <td class="number">{formatCount(bucket.answered)}</td>
            <td class="number">{formatCount(bucket.blocked)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {:else}
    <div class="frame" bind:clientWidth={width}>
      <!-- The chart takes focus so that the arrow keys can read its values. -->
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
      <svg
        bind:this={chart}
        role="img"
        aria-label={chartName}
        tabindex={isEmpty ? undefined : 0}
        {width}
        {height}
        onkeydown={isEmpty ? undefined : readWithKeys}
        onblur={stopReading}
        onpointerdown={readAtPointer}
        onpointermove={(event) => {
          if (event.pointerType !== 'touch') readAtPointer(event)
        }}
        onpointerleave={(event) => {
          if (event.pointerType !== 'touch') stopReading()
        }}
      >
        {#if readIndex !== null}
          <rect class="band" x={readIndex * slot} y={top} width={slot} height={bottom - top} />
        {/if}
        {#each gridLines as line (line.y)}
          <path class="grid" d="M0 {line.y + 0.5}H{plotWidth}" />
          <text class="value" x={width} y={line.y + 4}>{formatCount(line.value)}</text>
        {/each}
        {#if midnight >= 0}
          <path class="tick" d="M{midnight * slot} {top}V244" />
        {/if}
        {#if !isEmpty}
          {#each buckets as bucket, i (i)}
            <rect
              class={['answered-bar', { read: i === readIndex }]}
              x={i * slot + gap / 2}
              y={baseline - 1 - bucket.answered * scale}
              width={barWidth}
              height={bucket.answered * scale}
              rx="1"
            />
            <rect
              class="blocked-bar"
              x={i * slot + gap / 2}
              y={baseline + 1}
              width={barWidth}
              height={bucket.blocked * scale}
              rx="1"
            />
          {/each}
        {/if}
        <path class="baseline" d="M0 {baseline}H{plotWidth}" />
        <text class="value" x={width} y={baseline + 4}>0</text>
        {#each ticks as tick (tick.i)}
          {#if tick.i !== midnight}
            <path class="tick" d="M{tick.i * slot} {bottom}v5" />
          {/if}
          <text class="time" x={tick.i * slot + 5} y="226">{tick.time}</text>
        {/each}
        {#if midnight >= 0}
          <text class="day" x="0" y="243">Yesterday</text>
          <text class="day" x={midnight * slot + 5} y="243">Today</text>
        {/if}
      </svg>
      {#if isEmpty}
        <p>No queries yet. This page checks every 10 seconds.</p>
      {/if}
    </div>
  {/if}
</div>

<style>
  .block {
    display: flex;
    flex-direction: column;
    gap: 12px;
    margin-top: 8px;
  }

  .head,
  .reading {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 20px;
  }

  /* Without a reading it takes no space, and no gap either. */
  .reading:empty {
    position: absolute;
  }

  .item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .reading .item,
  .number {
    font-variant-numeric: tabular-nums;
  }

  .switch {
    margin-left: auto;
  }

  table {
    width: 100%;
    border-spacing: 0;
    table-layout: fixed;
  }

  th,
  td {
    padding: 8px 0 7px;
    border-bottom: 1px solid var(--line);
    font-weight: 400;
    text-align: left;
  }

  thead th {
    padding: 0 0 6px;
    border-color: var(--line-strong);
    color: var(--text-caption);
    font: 600 var(--type-caption) var(--font-text);
  }

  table .number {
    text-align: right;
  }

  .frame {
    position: relative;
    height: 252px;
  }

  svg {
    /* Out of the flow, so that the chart never holds its container wide. */
    position: absolute;
    display: block;
  }

  /* Browsers also draw a ring of their own on an SVG that was tapped or clicked. */
  svg:focus:not(:focus-visible) {
    outline: none;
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

  .band {
    fill: var(--hover);
  }

  .answered-bar {
    fill: var(--bar-answered);
  }

  .answered-bar.read {
    fill: var(--text);
  }

  .blocked-bar {
    fill: var(--mark-blocked);
  }

  text {
    font-size: 12px;
  }

  .value {
    fill: var(--text-caption);
    font-size: 11px;
    text-anchor: end;
  }

  .time {
    fill: var(--text-secondary);
  }

  .day {
    fill: var(--text-caption);
  }

  p {
    position: absolute;
    top: 116px;
    color: var(--text-secondary);
    font: 400 var(--type-sentence) var(--font-text);
  }

  @media (width < 768px) {
    h3 {
      flex: 1 1 100%;
    }
  }
</style>
