<!-- A local name: to read, to change, or to add. -->
<script lang="ts">
  import { getKnownClients } from '../../api/clients'
  import { load } from '../../api/load.svelte'
  import { getName, getZones } from '../../api/zones'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import LoadingRows from '../../ui/LoadingRows.svelte'
  import NameEditor from './NameEditor.svelte'
  import NameView from './NameView.svelte'

  interface Props {
    // Left out to add one.
    name?: string
    canChange: boolean
    // After saving and deleting.
    onChanged: () => void
    onClose: () => void
  }
  let { name, canChange, onChanged, onClose }: Props = $props()

  const loaded = load(async () => {
    const [saved, zones, known] = await Promise.all([name ? getName(name) : undefined, getZones(), getKnownClients()])
    return { saved, zones, known }
  })
  const isMissing = $derived(loaded.error?.code === 'not_found')
</script>

{#if isMissing}
  <Drawer title="This name is gone" {onClose}>
    <EmptyState title="It was deleted, or the address is wrong." />
  </Drawer>
{:else}
  <!-- The editor asks about unsaved changes itself. -->
  <Drawer kicker={name && 'Local name'} title={name ?? 'Add a name'} isName={Boolean(name)} isWide {onClose}>
    {#if loaded.data?.saved && !canChange}
      <NameView {...loaded.data} saved={loaded.data.saved} />
    {:else if loaded.data}
      {#key loaded.data}<NameEditor {...loaded.data} {onChanged} {onClose} />{/key}
    {:else if loaded.error}
      <EmptyState
        kind="failed"
        title={name ? 'The name could not be loaded.' : 'The zones could not be loaded.'}
        action={{ text: 'Retry', onChoose: loaded.reload }}
      >
        {loaded.error.message}
      </EmptyState>
    {:else}
      <LoadingRows />
    {/if}
  </Drawer>
{/if}
