<!-- One zone with its names. A name and the settings of the zone open in a drawer. -->
<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { isAtLeast } from '../../api/session'
  import { getNames, getZone } from '../../api/zones'
  import { getFrame } from '../../frame'
  import { closeTo, route } from '../../routing.svelte'
  import Page from '../../ui/Page.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import NameDrawer from '../record/NameDrawer.svelte'
  import LoadState from './LoadState.svelte'
  import NameTable from './NameTable.svelte'
  import ZoneDrawer from './ZoneDrawer.svelte'

  interface Props {
    // The name of the zone.
    zone: string
    // The name whose drawer is open.
    name?: string
  }
  let { zone: zoneName, name }: Props = $props()

  const canChange = isAtLeast(getFrame().me, 'editor')

  const loaded = load(async () => {
    const [zone, names] = await Promise.all([getZone(zoneName), getNames(zoneName)])
    return { zone, names }
  })
  const href = $derived(`/local-dns/${encodeURIComponent(zoneName)}`)
  const settingsHref = $derived(`${href}/settings`)
  const addHref = $derived(`${href}/add-name`)
  const isMissing = $derived(loaded.error?.code === 'not_found')
  const description = $derived.by(() => {
    if (!loaded.data) return undefined
    const { unlisted } = loaded.data.zone
    return `Names that are not listed here ${unlisted === 'forward' ? 'are looked up as usual' : 'do not exist'}.`
  })

  function closeDrawer() {
    closeTo(href)
  }

  async function finishChange() {
    closeDrawer()
    await loaded.reload()
  }

  function finishDeletingZone() {
    closeTo('/local-dns')
    showToast({ text: `Deleted the zone ${zoneName}.` })
  }
</script>

<Page
  title={zoneName}
  isName
  {description}
  isReadOnly={!canChange}
  parents={[{ text: 'Local DNS', href: '/local-dns' }]}
  action={isMissing || !canChange ? undefined : { text: 'Add name', href: addHref }}
  otherActions={isMissing ? [] : [{ text: 'Zone settings', href: settingsHref }]}
>
  {#if loaded.data}
    <NameTable {...loaded.data} {canChange} />
  {:else}
    <LoadState what="The zone" error={loaded.error} onRetry={loaded.reload} />
  {/if}
</Page>

{#if loaded.data}
  {#if route.path === settingsHref}
    <ZoneDrawer
      {...loaded.data}
      isReadOnly={!canChange}
      onSaved={finishChange}
      onDeleted={finishDeletingZone}
      onClose={closeDrawer}
    />
  {:else if name || (canChange && route.path === addHref)}
    {#key name}<NameDrawer {name} {canChange} onChanged={finishChange} onClose={closeDrawer} />{/key}
  {/if}
{/if}
