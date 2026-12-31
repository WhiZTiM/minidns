<!-- One zone, with its names or its settings. -->
<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { isAtLeast } from '../../api/session'
  import { getNames, getZone } from '../../api/zones'
  import { getFrame } from '../../frame'
  import { route } from '../../routing.svelte'
  import Page from '../../ui/Page.svelte'
  import LoadState from './LoadState.svelte'
  import NameTable from './NameTable.svelte'
  import ZoneSettings from './ZoneSettings.svelte'

  let { zone: name }: { zone: string } = $props()

  const canChange = isAtLeast(getFrame().me, 'editor')

  const loaded = load(async () => {
    const [zone, names] = await Promise.all([getZone(name), getNames(name)])
    return { zone, names }
  })
  const href = $derived(`/local-dns/${encodeURIComponent(name)}`)
  const settingsHref = $derived(`${href}/settings`)
  const isMissing = $derived(loaded.error?.code === 'not_found')
  const isSettings = $derived(route.path === settingsHref)
  const description = $derived.by(() => {
    if (!loaded.data) return undefined
    const { unlisted } = loaded.data.zone
    return `Names that are not listed here ${unlisted === 'forward' ? 'are looked up as usual' : 'do not exist'}.`
  })
</script>

<Page
  title={name}
  isName
  {description}
  isReadOnly={!canChange}
  parents={[{ text: 'Local DNS', href: '/local-dns' }]}
  tabs={isMissing
    ? []
    : [
        { text: 'Names', href, count: loaded.data?.names.length },
        { text: 'Settings', href: settingsHref },
      ]}
  currentHref={route.path}
  action={isMissing || !canChange ? undefined : { text: 'Add name', href: `${href}/add-name` }}
>
  {#if !loaded.data}
    <LoadState what="The zone" error={loaded.error} onRetry={loaded.reload} />
  {:else if isSettings}
    <ZoneSettings {...loaded.data} {canChange} onSaved={loaded.reload} />
  {:else}
    <NameTable {...loaded.data} {canChange} />
  {/if}
</Page>
