<script lang="ts">
  import { getKnownClients } from '../../api/clients'
  import { load } from '../../api/load.svelte'
  import { getName, getZones } from '../../api/zones'
  import LoadState from '../local-dns/LoadState.svelte'
  import Page from '../../ui/Page.svelte'
  import NameEditor from './NameEditor.svelte'

  interface Props {
    // Left out if the name is added from the list of zones.
    zone?: string
    // Left out for a new name.
    name?: string
  }
  let { zone, name }: Props = $props()

  const loaded = load(async () => {
    const [saved, zones, known] = await Promise.all([name ? getName(name) : undefined, getZones(), getKnownClients()])
    return { saved, zones, known }
  })
</script>

{#if loaded.data}
  {#key loaded.data}<NameEditor {...loaded.data} fromZone={zone} />{/key}
{:else}
  <Page title={name ?? 'Add name'} isName={Boolean(name)} parents={[{ text: 'Local DNS', href: '/local-dns' }]}>
    <LoadState what={name ? 'The name' : 'The zones'} error={loaded.error} onRetry={loaded.reload} />
  </Page>
{/if}
