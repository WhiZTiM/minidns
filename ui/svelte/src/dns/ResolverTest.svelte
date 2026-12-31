<!-- Asks a resolver once, also before it is saved, and says how fast it answered. -->
<script lang="ts">
  import { describeRefusal } from '../api/api'
  import { testResolver, type ResolverAddress } from '../api/upstreams'
  import Button from '../ui/Button.svelte'
  import Status from '../ui/Status.svelte'

  interface Props {
    resolver: ResolverAddress
    // Does not wait for the button.
    isAutomatic?: boolean
  }
  let { resolver, isAutomatic }: Props = $props()

  let testing = $state<string>()
  let result = $state.raw<{ about: string; tookMs?: number; error?: string }>()

  const address = $derived(resolver.address)
  const about = $derived(JSON.stringify([address, resolver.protocol, resolver.bootstrap]))
  // About other settings they would be wrong.
  const isTesting = $derived(testing === about)
  const shown = $derived(result?.about === about ? result : undefined)

  $effect(() => {
    if (isAutomatic) test(about)
  })

  async function test(tested: string) {
    testing = tested
    try {
      result = { about: tested, ...(await testResolver(resolver)) }
    } catch (error) {
      const { save, fields } = describeRefusal(error)
      result = { about: tested, error: fields.address ?? fields.bootstrap ?? save.text }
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
      <Status kind="ok"><code>{address}</code> works. It answered in {shown.tookMs} ms</Status>
    {:else if shown}
      <Status kind="bad">{#if shown.error}{shown.error}{:else}<code>{address}</code> does not answer{/if}</Status>
    {/if}
  </span>
  <Button look="link" disabled={isTesting} onclick={() => test(about)}>
    {shown ? 'Test again' : 'Test this address'}
  </Button>
</div>

<style>
  .empty {
    position: absolute;
  }
</style>
