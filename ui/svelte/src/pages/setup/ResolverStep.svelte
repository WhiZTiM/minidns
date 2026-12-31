<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { getSetup } from '../../api/setup'
  import { getPublicResolvers, getUpstreams } from '../../api/upstreams'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import ResolverForm from './ResolverForm.svelte'
  import SetupFrame from './SetupFrame.svelte'

  const choices = load(async () => {
    const [setup, publicResolvers, { groups }] = await Promise.all([getSetup(), getPublicResolvers(), getUpstreams()])
    return { current: setup.currentResolver, publicResolvers, saved: groups[0].resolvers[0] }
  })
</script>

<SetupFrame
  title="Who should minidns ask for the address of a site?"
  description="Before a device can open a site such as www.example.com, it needs its address. minidns asks another DNS
    server for it. You can change this later in the menu, under Upstreams."
  step={2}
>
  {#if choices.data}
    <ResolverForm {...choices.data} />
  {:else if choices.error}
    <EmptyState
      kind="failed"
      title="The DNS servers could not be loaded."
      action={{ text: 'Retry', onChoose: choices.reload }}
    >
      {choices.error.message}
    </EmptyState>
  {:else}
    <LoadingRows />
  {/if}
</SetupFrame>
