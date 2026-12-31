<script lang="ts">
  import { getKnownClients } from '../../api/clients'
  import { load } from '../../api/load.svelte'
  import { isAtLeast } from '../../api/session'
  import { getName, getZones } from '../../api/zones'
  import { getFrame } from '../../frame'
  import LoadState from '../local-dns/LoadState.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Page from '../../ui/Page.svelte'
  import NameEditor from './NameEditor.svelte'
  import NameView from './NameView.svelte'

  interface Props {
    // Left out if the name is added from the list of zones.
    zone?: string
    // Left out for a new name.
    name?: string
  }
  let { zone, name }: Props = $props()

  const canChange = isAtLeast(getFrame().me, 'editor')

  const loaded = load(async () => {
    const [saved, zones, known] = await Promise.all([name ? getName(name) : undefined, getZones(), getKnownClients()])
    return { saved, zones, known }
  })
</script>

{#if loaded.data?.saved && !canChange}
  <NameView {...loaded.data} saved={loaded.data.saved} />
{:else if loaded.data && canChange}
  {#key loaded.data}<NameEditor {...loaded.data} fromZone={zone} />{/key}
{:else}
  <Page title={name ?? 'Add name'} isName={Boolean(name)} parents={[{ text: 'Local DNS', href: '/local-dns' }]}>
    {#if loaded.data}
      <EmptyState title="You cannot add a name." action={{ text: 'Open Local DNS', href: '/local-dns' }}>
        Ask an administrator to make you an editor.
      </EmptyState>
    {:else}
      <LoadState what={name ? 'The name' : 'The zones'} error={loaded.error} onRetry={loaded.reload} />
    {/if}
  </Page>
{/if}
