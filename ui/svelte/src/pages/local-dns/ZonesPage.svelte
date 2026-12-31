<script lang="ts">
  import { load } from '../../api/load.svelte'
  import { isAtLeast } from '../../api/session'
  import { getZones, type Zone } from '../../api/zones'
  import { formatCount } from '../../format'
  import { getFrame } from '../../frame'
  import { closeTo, route } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Page from '../../ui/Page.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import NameDrawer from '../record/NameDrawer.svelte'
  import AddZoneDrawer from './AddZoneDrawer.svelte'
  import LoadState from './LoadState.svelte'

  const canChange = isAtLeast(getFrame().me, 'editor')

  type ListedZone = Zone & { nameCount: number }

  const columns: Column<ListedZone>[] = [
    { title: 'Zone', kind: 'name', text: (zone) => zone.name, width: 40, phone: 'title' },
    { title: 'Names that are not listed', cell: unlisted, width: 40, phone: 'second' },
    { title: 'Names', kind: 'number', cell: nameCount, phone: 'title-end' },
  ]

  const zones = load(getZones)
  const isEmpty = $derived(zones.data?.length === 0)

  function closeDrawer() {
    closeTo('/local-dns')
  }

  async function finishChange() {
    closeDrawer()
    await zones.reload()
  }

  function finishAddingZone(name: string) {
    showToast({ text: `Added the zone ${name}.` })
    return finishChange()
  }
</script>

{#snippet unlisted(zone: ListedZone)}
  {const words = $derived(zone.unlisted === 'forward' ? 'are looked up as usual' : 'do not exist')}
  <span class="only-phone">Other names {words}</span>
  <span class="only-wide">{words[0].toUpperCase()}{words.slice(1)}</span>
{/snippet}
{#snippet nameCount(zone: ListedZone)}
  {formatCount(zone.nameCount)}<span class="only-phone">&nbsp;{zone.nameCount === 1 ? 'name' : 'names'}</span>
{/snippet}
{#snippet firstName()}Give the machines in your home a name, such as <code>nas.home.example.com</code>.{/snippet}

<Page
  title="Local DNS"
  description="Names that minidns answers itself, for the machines in your home."
  isReadOnly={!canChange}
  action={isEmpty || !canChange ? undefined : { text: 'Add name', href: '/local-dns/add-name' }}
  otherActions={isEmpty || !canChange ? [] : [{ text: 'Add zone', href: '/local-dns/add-zone' }]}
>
  {#if isEmpty}
    <EmptyState title={firstName} action={canChange ? { text: 'Add name', href: '/local-dns/add-name' } : undefined}>
      minidns puts the name in a zone, and makes the zone if there is none yet.
    </EmptyState>
  {:else if zones.data}
    <Table
      label="Zones"
      {columns}
      rows={zones.data}
      getKey={(zone) => zone.name}
      detailHref={(zone) => `/local-dns/${encodeURIComponent(zone.name)}`}
    />
  {:else}
    <LoadState what="The zones" error={zones.error} onRetry={zones.reload} />
  {/if}
</Page>

{#if canChange && zones.data}
  {#if route.path === '/local-dns/add-zone'}
    <AddZoneDrawer onAdded={finishAddingZone} onClose={closeDrawer} />
  {:else if route.path === '/local-dns/add-name'}
    <NameDrawer {canChange} onChanged={finishChange} onClose={closeDrawer} />
  {/if}
{/if}
