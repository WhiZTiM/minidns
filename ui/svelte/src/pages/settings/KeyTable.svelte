<script lang="ts">
  import { isInConflict } from '../../api/cluster'
  import type { Setting } from '../../api/settings'
  import { getFrame } from '../../frame'
  import { route, setQuery } from '../../routing.svelte'
  import EmptyState from '../../ui/EmptyState.svelte'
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
    { title: 'Key', kind: 'name', text: ({ key }) => key, width: 32, phone: 'title' },
    { title: 'Value', kind: 'name', text: getValue, width: 16, phone: 'title-end' },
    { title: 'Comes from', cell: source, width: isAlone ? undefined : 24, phone: 'second' },
    ...(isAlone ? [] : [nodeColumn]),
  ])

  function isLocked({ key }: Setting) {
    return isInConflict(frame.cluster, 'setting', key)
  }
</script>

{#snippet source(setting: Setting)}
  <Source {setting} {isAlone} />
{/snippet}
{#snippet onNodes({ nodeValues = {} }: Setting)}
  {#each Object.entries(nodeValues) as [node, value] (node)}
    <div>{node}: <code>{value}</code></div>
  {:else}<span class="only-phone">None</span>
  {/each}
{/snippet}
{#snippet conflict()}<ConflictNote noun="setting" />{/snippet}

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
      hasBelow={isLocked}
      below={conflict}
    />
  {/if}
</div>

<style>
  .search {
    max-width: 320px;
  }
</style>
