<script lang="ts">
  import { ApiError } from '../../api/api'
  import { getClientGroups, updateClientGroup, type ClientGroup, type UngroupedDevice } from '../../api/clientGroups'
  import { getKnownClients } from '../../api/clients'
  import { load } from '../../api/load.svelte'
  import { isAtLeast } from '../../api/session'
  import { readPrefix } from '../../dns/addresses'
  import type { Client } from '../../dns/clients'
  import { formatCount } from '../../format'
  import { getFrame } from '../../frame'
  import { closeTo, route } from '../../routing.svelte'
  import AndMore from '../../ui/AndMore.svelte'
  import Drawer from '../../ui/Drawer.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Page from '../../ui/Page.svelte'
  import { showToast } from '../../ui/showToast.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import { describeOverlaps } from './describe'
  import GroupDrawer from './GroupDrawer.svelte'
  import UngroupedDevices from './UngroupedDevices.svelte'

  // The group whose drawer is open.
  let { id }: { id?: string } = $props()

  const href = '/client-groups'
  const adding = { text: 'Add group', href: `${href}/add` }
  const columns: Column<ClientGroup>[] = [
    { title: 'Group', text: (group) => group.name, width: 16, phone: 'title' },
    { title: 'Addresses', cell: addresses, width: 40, phone: 'second', opened: otherAddresses },
    { title: 'Used in', cell: uses, width: 18, phone: 'third' },
    { title: 'Devices seen today', kind: 'number', cell: devices, phone: 'title-end' },
  ]

  const { me } = getFrame()
  const canChange = isAtLeast(me, 'editor')
  const loaded = load(getClientGroups)
  const known = load(getKnownClients)

  const groups = $derived(loaded.data?.groups)
  const openGroup = $derived(groups?.find((group) => group.id === id))
  const isAdding = $derived(canChange && route.path === adding.href)

  function makeClient(prefix: string): Client {
    const name = known.data?.devices.find((device) => device.address === prefix)?.name
    return { kind: 'address', prefix, name }
  }

  // The device that a new group starts with.
  function getFirstClients() {
    const prefix = readPrefix(route.query.get('address') ?? '')
    return prefix ? [makeClient(prefix.text)] : []
  }

  function closeDrawer() {
    closeTo(href)
  }

  async function finishChange() {
    closeDrawer()
    await loaded.reload()
  }

  async function addDevice(device: UngroupedDevice, group: ClientGroup) {
    const { id, name, prefixes } = group
    if (!(await change(() => updateClientGroup(id, { name, prefixes: [...prefixes, device.address] })))) return
    showToast({
      text: `Added ${device.name ?? device.address} to ${name}.`,
      onUndo: () => change(() => updateClientGroup(id, { name, prefixes })),
    })
  }

  // Returns whether it was saved.
  async function change(write: () => Promise<unknown>) {
    try {
      await write()
      await loaded.reload()
      return true
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      showToast({ text: error.message })
      return false
    }
  }
</script>

{#snippet addresses(group: ClientGroup)}
  <AndMore count={group.prefixes.length - 1}><code>{group.prefixes[0]}</code></AndMore>
{/snippet}
{#snippet otherAddresses(group: ClientGroup)}
  {#each group.prefixes.slice(1) as prefix (prefix)}<div><code>{prefix}</code></div>{/each}
  {#each describeOverlaps(group) as note (note)}<div class="small secondary">{note}</div>{/each}
{/snippet}
{#snippet uses(group: ClientGroup)}
  {const count = $derived(group.uses.length)}
  {#if count > 0}<span class="only-phone">Used in</span> {count} {count === 1 ? 'place' : 'places'}
  {:else}
    <span class="caption"><span class="only-phone">Used nowhere yet</span><span class="only-wide">Nowhere yet</span></span>
  {/if}
{/snippet}
{#snippet devices(group: ClientGroup)}
  {formatCount(group.deviceCount)}<span class="only-phone">
    &nbsp;{group.deviceCount === 1 ? 'device' : 'devices'} today
  </span>
{/snippet}

<Page
  title="Client groups"
  description="Named sets of devices, for when some of them should get different answers, blocking or upstream servers."
  isReadOnly={!canChange}
  action={canChange && groups?.length !== 0 ? adding : undefined}
>
  {#if loaded.error}
    <EmptyState
      kind="failed"
      title="The client groups could not be loaded."
      action={{ text: 'Retry', onChoose: loaded.reload }}
    >
      {loaded.error.message}
    </EmptyState>
  {:else if groups?.length === 0}
    <EmptyState
      title="You only need groups to treat some clients differently."
      action={canChange ? adding : undefined}
    >
      For example to keep a blocklist away from the TVs, or to give guests another answer for a name. Without groups,
      every device is treated the same.
    </EmptyState>
  {:else}
    <div class="columns">
      <Table
        label="Client groups"
        {columns}
        rows={groups}
        getKey={(group) => group.id}
        canOpen={(group) => group.prefixes.length > 1 || group.overlaps.length > 0}
        detailHref={(group) => `${href}/${group.id}`}
      />
      {#if groups && loaded.data!.ungrouped.length > 0}
        <UngroupedDevices devices={loaded.data!.ungrouped} {groups} {canChange} onAdd={addDevice} />
      {/if}
    </div>
  {/if}
</Page>

{#if isAdding && known.data}
  <GroupDrawer clients={getFirstClients()} isReadOnly={false} onSaved={finishChange} onClose={closeDrawer} />
{:else if openGroup && known.data}
  {#key openGroup.id}
    <GroupDrawer
      group={openGroup}
      clients={openGroup.prefixes.map(makeClient)}
      isReadOnly={!canChange}
      onSaved={finishChange}
      onDeleted={finishChange}
      onClose={closeDrawer}
    />
  {/key}
{:else if id && groups && !openGroup}
  <Drawer title="This group is gone" onClose={closeDrawer}>
    <EmptyState title="It was deleted, or the address is wrong." />
  </Drawer>
{/if}
