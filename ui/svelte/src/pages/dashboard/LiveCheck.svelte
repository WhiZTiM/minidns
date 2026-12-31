<!-- Whether the first query has arrived at a new installation. -->
<script lang="ts">
  import ProgressSteps from '../../ui/ProgressSteps.svelte'
  import Section from '../../ui/Section.svelte'

  let { address }: { address: string } = $props()
</script>

{#snippet answers()}minidns answers on <code>{address}</code>{/snippet}

<Section title="Is it working?">
  <div class="related">
    <ProgressSteps
      steps={[
        { text: answers, state: 'done' },
        {
          text: 'Waiting for the first device',
          state: 'now',
          detail: 'A device may need a minute, or a reconnect to the Wi-Fi, before it asks here.',
        },
      ]}
    />
    <p class="small secondary">
      Nothing arriving? <a href="/lookup">Try a name yourself</a> to see that minidns answers.
    </p>
  </div>
</Section>
