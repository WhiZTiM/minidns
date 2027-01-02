<!-- What explains a jump in the charts. Pointing at a row shows its moment in them. -->
<script lang="ts">
  import type { ClusterEvent, Measurements } from '../../../api/measurements'
  import { isPhone } from '../../../ui/isPhone'
  import Section from '../../../ui/Section.svelte'
  import Table from '../../../ui/Table.svelte'
  import type { Reading } from './reading.svelte'
  import { findStep, formatMoment } from './times'

  interface Props {
    events: ClusterEvent[]
    measurements: Measurements
    reading: Reading
  }
  let { events, measurements, reading }: Props = $props()

  function read(event: PointerEvent) {
    const row = (event.target as Element).closest<HTMLElement>('[data-row-key]')
    reading.index = row ? findStep(measurements, Number(row.dataset.rowKey)) : null
  }

  function stop(event: PointerEvent) {
    if (event.pointerType !== 'touch') reading.index = null
  }
</script>

<Section title="What happened">
  <div class="lines">
    <p class="small secondary">{isPhone.current ? 'Tap' : 'Point at'} a row to see the moment in the charts.</p>
    <!-- The arrow keys read the same moments in the charts. -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div onpointerover={read} onpointerleave={stop}>
      <Table
        label="What happened"
        rows={events}
        getKey={({ at }) => String(at)}
        columns={[
          { title: 'Time', width: 20, text: ({ at }) => formatMoment(at, measurements.period), phone: 'title-end' },
          { title: 'What', text: ({ text }) => text, phone: 'title' },
        ]}
      />
    </div>
  </div>
</Section>
