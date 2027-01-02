<!-- What one machine has to do. -->
<script lang="ts">
  import type { Measurements, NodeMeasurements } from '../../../api/measurements'
  import { formatDuration } from '../../../format'
  import { getFrame } from '../../../frame'
  import Verdict from '../../../ui/Verdict.svelte'
  import LineChart from './LineChart.svelte'
  import { Reading } from './reading.svelte'
  import { stepNames } from './times'
  import { formatDegrees, formatGB, formatMB, formatMilliseconds, formatShare } from './units'
  import WhatHappened from './WhatHappened.svelte'

  interface Props {
    name: string
    node: NodeMeasurements
    measurements: Measurements
  }
  let { name, node, measurements }: Props = $props()

  const frame = getFrame()
  const reading = new Reading()

  const events = $derived(measurements.events.filter(({ nodes }) => nodes.includes(name)))
  const shared = $derived({ measurements, reading, events: events.map(({ at }) => at) })
  const isFull = $derived(frame.cluster.fullDisk?.node === name)
  const sentence = $derived.by(() => {
    const age = formatDuration(Date.now() - node.runningSince)
    if (frame.cluster.nodes.length === 1) return `minidns has run for ${age}.`
    return `It is ${name === frame.cluster.primary ? 'the primary' : 'a standby'}, and has run for ${age}.`
  })
</script>

<Verdict kind={isFull ? 'warn' : 'ok'} title={isFull ? `The disk of ${name} is full.` : `${name} has plenty of room.`}>
  {sentence}
</Verdict>
<div class="charts">
  <LineChart
    {...shared}
    title="CPU"
    note="average, and the highest in grey"
    values={node.cpu}
    highest={node.cpuHighest}
    now={node.now.cpu}
    to={100}
    format={formatShare}
  />
  <LineChart
    {...shared}
    title="Memory of minidns"
    values={node.memoryMB}
    now={node.now.memoryMB}
    limit={measurements.memoryLimitMB}
    format={formatMB}
  />
  <LineChart
    {...shared}
    title="Free disk space"
    values={node.freeDiskGB}
    now={node.now.freeDiskGB}
    format={formatGB}
  />
  <LineChart
    {...shared}
    title="Written to disk"
    note="per {stepNames[measurements.period]}"
    values={node.writtenMB}
    hasBars
    format={formatMB}
  />
  {#if node.temperature}
    <LineChart
      {...shared}
      title="Temperature"
      values={node.temperature}
      now={node.now.temperature}
      from={20}
      to={90}
      format={formatDegrees}
    />
  {/if}
  <LineChart
    {...shared}
    title="Slow answers"
    note="99 of 100 are faster"
    values={node.slowAnswerMs}
    now={node.now.slowAnswerMs}
    format={formatMilliseconds}
  />
</div>
{#if events.length > 0}<WhatHappened {events} {measurements} {reading} />{/if}

<style>
  .charts {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 24px;
  }

  @media (width < 768px) {
    .charts {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
