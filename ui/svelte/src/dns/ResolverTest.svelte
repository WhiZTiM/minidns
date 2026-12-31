<!-- Asks a resolver once, also before it is saved, and says how fast it answered. -->
<script lang="ts">
  import { describeRefusal } from '../api/api'
  import { testResolver } from '../api/upstreams'
  import Button from '../ui/Button.svelte'
  import Status from '../ui/Status.svelte'

  interface Props {
    address: string
    // Does not wait for the button.
    isAutomatic?: boolean
  }
  let { address, isAutomatic }: Props = $props()

  let testing = $state<string>()
  let result = $state.raw<{ address: string; tookMs?: number; error?: string }>()
  // About another address they would be wrong.
  const isTesting = $derived(testing === address)
  const shown = $derived(result?.address === address ? result : undefined)

  $effect(() => {
    if (isAutomatic) test(address)
  })

  async function test(tested: string) {
    testing = tested
    try {
      result = { address: tested, ...(await testResolver({ address: tested })) }
    } catch (error) {
      result = { address: tested, error: describeRefusal(error).save.text }
    }
    if (testing === tested) testing = undefined
  }
</script>

<div class="row small">
  <!-- It is there from the start, or a screen reader would miss the first result. -->
  <span role="status" class={{ empty: !isTesting && !shown }}>
    {#if isTesting}
      <span class="secondary">Asking <code>{address}</code></span>
    {:else if shown?.tookMs}
      <Status kind="ok"><code>{address}</code> answered in {shown.tookMs} ms</Status>
    {:else if shown}
      <Status kind="bad">{#if shown.error}{shown.error}{:else}<code>{address}</code> does not answer{/if}</Status>
    {/if}
  </span>
  <Button look="link" disabled={isTesting} onclick={() => test(address)}>
    {shown ? 'Test again' : 'Test this address'}
  </Button>
</div>

<style>
  .empty {
    position: absolute;
  }
</style>
