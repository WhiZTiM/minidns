<script lang="ts">
  import { isInConflict } from '../../api/cluster'
  import type { Setting } from '../../api/settings'
  import { getFrame } from '../../frame'
  import { route, setQuery } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
  import Status from '../../ui/Status.svelte'
  import Table, { type Column } from '../../ui/Table.svelte'
  import TextField from '../../ui/TextField.svelte'
  import ConflictNote from '../ConflictNote.svelte'
  import { getSettingHref } from './openSetting'
  import Source from './Source.svelte'
  import { getValue } from './values'

  let { settings }: { settings: Setting[] } = $props()

  const frame = getFrame()

  const isAlone = $derived(frame.cluster.nodes.length === 1)
  const searched = $derived(route.query.get('search') ?? '')
  const found = $derived(settings.filter(({ key }) => key.includes(searched.trim().toLowerCase())))

  const nodeColumn: Column<Setting> = { title: 'Different on a node', cell: onNodes, phone: 'more' }
  const columns: Column<Setting>[] = $derived([
    { title: 'Key', kind: 'name', text: ({ key }) => key, width: 35, phone: 'title' },
    { title: 'Value', cell: value, width: 22, phone: 'title-end', opened: versionInUse },
    { title: 'Comes from', cell: source, width: isAlone ? undefined : 23, phone: 'second' },
    ...(isAlone ? [] : [nodeColumn]),
  ])

  function isLocked({ key }: Setting) {
    return isInConflict(frame.cluster, 'setting', key)
  }
</script>

{#snippet value(setting: Setting)}
  {#if isLocked(setting)}<Status kind="warn" isMarkLast><strong>Two versions</strong></Status>
  {:else}<code>{getValue(setting)}</code>{/if}
{/snippet}
{#snippet versionInUse(setting: Setting)}
  <div class="lines small">
    <p>In use now: <code>{getValue(setting)}</code></p>
    <ConflictNote noun="setting" />
  </div>
{/snippet}
{#snippet source(setting: Setting)}
  <Source {setting} {isAlone} />
{/snippet}
{#snippet onNodes({ nodeValues = {} }: Setting)}
  {const values = $derived(Object.entries(nodeValues))}
  {#if values.length > 1}{values.length} nodes
  {:else if values.length === 1}{values[0][0]}: <code>{values[0][1]}</code>
  {:else}<span class="only-phone">None</span>{/if}
{/snippet}

<div class="related">
  <div class="search">
    <TextField
      label="Search keys"
      type="search"
      isLabelHidden
      placeholder="Search keys"
      bind:value={() => searched, (typed) => setQuery({ search: typed || undefined })}
    />
  </div>
  {#if found.length === 0}
    <EmptyState
      kind="filtered"
      title="No key contains “{searched}”."
      action={{ text: 'Clear search', onChoose: () => setQuery({ search: undefined }) }}
    />
  {:else}
    <Table
      label="All settings"
      {columns}
      rows={found}
      getKey={({ key }) => key}
      detailHref={({ key }) => getSettingHref(key)}
      canOpen={isLocked}
    />
  {/if}
</div>

<style>
  .search {
    max-width: 320px;
  }
</style>
